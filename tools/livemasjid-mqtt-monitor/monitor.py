#!/usr/bin/env python3
"""LiveMasjid MQTT Monitor: SQLite event journal and read-only web dashboard."""
import argparse
import csv
import datetime as dt
import ipaddress
import io
import json
import os
from pathlib import Path
import signal
import socket
import sqlite3
import subprocess
import sys
import threading
import time
import urllib.parse
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

VERSION = "1.0.0"
UTC = dt.timezone.utc
STATE_TYPES = ("attempt", "connected", "registered", "connect_error", "subscribe_error",
               "disconnected", "retry", "stopped", "worker_start", "worker_exit", "monitor_start")
FIELDS = ("time", "type", "site", "public_ip", "ip_observed_at", "client_id", "attempt",
          "detail", "elapsed_ms", "session_ms", "retry_ms", "failures", "messages",
          "status_messages", "last_message", "last_status")
NUMERIC = {"attempt", "elapsed_ms", "session_ms", "retry_ms", "failures", "messages", "status_messages"}


def utcnow():
    return dt.datetime.now(UTC)


def stamp(value=None):
    return (value or utcnow()).isoformat(timespec="milliseconds").replace("+00:00", "Z")


def parse_time(value):
    return dt.datetime.fromisoformat(value.replace("Z", "+00:00"))


def classify(event):
    kind = event.get("type", "")
    if kind == "connect_error":
        detail = event.get("detail", "").lower()
        if "lookup " in detail or "no such host" in detail or "temporary failure in name resolution" in detail:
            return "DNS failure (reported by MQTT client)"
        if "connection refused" in detail:
            return "TCP connection refused"
        if "dial tcp" in detail and ("timeout" in detail or "deadline" in detail):
            return "TCP connection timeout"
        if "network is unreachable" in detail or "no route to host" in detail:
            return "Network unreachable"
        if "not authorized" in detail or "bad user" in detail or "identifier rejected" in detail:
            return "MQTT broker rejection"
        if "timed out" in detail or "timeout" in detail:
            return "Connection/acknowledgement timeout"
        return "MQTT connection failure"
    return {
        "subscribe_error": "Subscription failure", "disconnected": "Connection lost",
        "retry": "Retry scheduled", "registered": "Subscription accepted",
        "connected": "Broker accepted connection", "attempt": "Connection attempt",
        "heartbeat": "Connected heartbeat", "traffic": "Status-feed traffic",
        "ip_changed": "Public IP changed", "ip_observed": "Public IP observed",
        "ip_error": "Public IP lookup failed", "worker_exit": "Worker terminated",
        "worker_start": "Worker started", "monitor_start": "Monitor started",
        "stopped": "Worker stopped", "worker_output": "Worker diagnostic",
    }.get(kind, kind)


class Monitor:
    def __init__(self, args):
        self.args = args
        self.path = Path(args.data_dir) / "events.sqlite3"
        self.path.parent.mkdir(parents=True, exist_ok=True)
        self.stop = threading.Event()
        self.lock = threading.RLock()
        self.process = None
        self.state = {"status": "Starting", "stage": "monitor_start", "detail": "",
                      "client_id": "", "attempt": 0, "session_started": None,
                      "retry_at": None, "last_registered": None, "last_message": None,
                      "last_status": None, "messages": 0, "status_messages": 0,
                      "public_ip": None, "ip_observed_at": None, "ip_error": None,
                      "failures": 0, "last_failure": None}
        with self.db() as db:
            db.execute("PRAGMA journal_mode=WAL")
            definitions = ", ".join(f"{x} {'INTEGER' if x in NUMERIC else 'TEXT'}" for x in FIELDS)
            db.execute(f"CREATE TABLE IF NOT EXISTS events (id INTEGER PRIMARY KEY, {definitions}, classification TEXT, raw TEXT)")
            db.execute("CREATE INDEX IF NOT EXISTS events_time ON events(time)")
            db.execute("CREATE INDEX IF NOT EXISTS events_type_time ON events(type,time)")
            previous = db.execute("SELECT public_ip, ip_observed_at FROM events WHERE public_ip IS NOT NULL ORDER BY id DESC LIMIT 1").fetchone()
            if previous:
                self.state["public_ip"], self.state["ip_observed_at"] = previous
        self.started = stamp()
        self.record({"type": "monitor_start", "detail": f"Monitor {VERSION}; {socket.gethostname()}; broker={args.host}:{args.port}"})

    def db(self):
        db = sqlite3.connect(self.path, timeout=10)
        db.row_factory = sqlite3.Row
        return db

    def record(self, ev):
        with self.lock:
            ev = dict(ev)
            try:
                ev["time"] = stamp(parse_time(ev["time"])) if ev.get("time") else stamp()
            except (ValueError, TypeError):
                ev["time"] = stamp()
            ev["site"] = self.args.site
            ev["public_ip"] = self.state["public_ip"]
            ev["ip_observed_at"] = self.state["ip_observed_at"]
            ev["classification"] = classify(ev)
            columns = FIELDS + ("classification", "raw")
            ev["raw"] = json.dumps(ev, ensure_ascii=True, separators=(",", ":"))
            with self.db() as db:
                db.execute(f"INSERT INTO events ({','.join(columns)}) VALUES ({','.join('?' for _ in columns)})",
                           [ev.get(c) for c in columns])
            self.update(ev)
        if ev["type"] != "heartbeat":
            print(f'{ev["time"]} {ev["type"]}: {ev.get("detail", "")}', flush=True)

    def update(self, ev):
        s = self.state
        k = ev["type"]
        if k == "worker_start":
            s.update(status="Starting", stage=k, client_id=ev.get("client_id"), attempt=0,
                     session_started=None, retry_at=None, failures=0, messages=0, status_messages=0,
                     last_message=None, last_status=None, detail=ev.get("detail"))
        if k == "attempt":
            s.update(status="Connecting", stage=k, attempt=ev.get("attempt"), detail=ev.get("detail"),
                     client_id=ev.get("client_id"), session_started=None, retry_at=None,
                     messages=0,status_messages=0,last_message=None,last_status=None)
        if k == "connected":
            s.update(status="Subscribing", stage=k, detail=ev.get("detail"))
        if k == "registered":
            s.update(status="Connected", stage=k, session_started=ev["time"], last_registered=ev["time"],
                     retry_at=None, detail=ev.get("detail"))
        if k in ("registered","traffic","heartbeat","disconnected","stopped"):
            for key in ("messages","status_messages","last_message","last_status"):
                if ev.get(key) is not None:
                    s[key] = ev[key] or (None if key.startswith("last_") else 0)
        if k in ("connect_error", "subscribe_error", "disconnected", "worker_exit"):
            s.update(status="Disconnected", stage=k, detail=ev.get("detail"),
                     session_started=None, last_failure=ev["time"], retry_at=None)
        if k == "retry":
            retry_at = parse_time(ev["time"]) + dt.timedelta(milliseconds=ev.get("retry_ms", 0))
            s.update(status="Backoff", stage=k, detail=ev.get("detail"), failures=ev.get("failures", 0),
                     retry_at=stamp(retry_at),session_started=None)
        if k == "stopped":
            s.update(status="Stopped",stage=k,session_started=None,retry_at=None,detail=ev.get("detail"))

    def check_ip(self):
        if self.args.ip_interval == 0:
            return
        try:
            req = urllib.request.Request(self.args.ip_url, headers={"User-Agent": f"LiveMasjid-MQTT-Monitor/{VERSION}"})
            with urllib.request.urlopen(req, timeout=5) as response:
                value = str(ipaddress.ip_address(response.read(128).decode("ascii").strip()))
            with self.lock:
                previous = self.state["public_ip"]
                self.state.update(public_ip=value, ip_observed_at=stamp(), ip_error=None)
                self.record({"type": "ip_changed" if previous and previous != value else "ip_observed",
                             "detail": f"{previous} -> {value}" if previous and previous != value else value})
        except Exception as exc:
            with self.lock:
                self.state["ip_error"] = str(exc)
                self.record({"type": "ip_error", "detail": str(exc)})

    def maintenance(self):
        while not self.stop.wait(self.args.ip_interval if self.args.ip_interval else 300):
            self.check_ip()
            self.prune()

    def prune(self):
        cutoff = stamp(utcnow() - dt.timedelta(days=self.args.retention_days))
        try:
            with self.db() as db:
                db.execute("DELETE FROM events WHERE time < ?", (cutoff,))
        except Exception as exc:
            print(f"Retention cleanup failed: {exc}", file=sys.stderr, flush=True)

    def worker_loop(self):
        # One bounded independent-IP lookup before first broker connection;
        # no extra DNS/TCP probes against LiveMasjid.
        self.check_ip()
        threading.Thread(target=self.maintenance, daemon=True).start()
        while not self.stop.is_set():
            cmd = [self.args.worker, "-host", self.args.host, "-port", str(self.args.port)]
            if self.args.events:
                cmd.append("-events")
            try:
                with self.lock:
                    if self.stop.is_set():
                        break
                    self.process = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                                    text=True, encoding="utf-8", errors="replace", bufsize=1)
                    proc = self.process
                for line in proc.stdout:
                    try:
                        event = json.loads(line)
                        if not isinstance(event, dict) or not event.get("type"):
                            raise ValueError("invalid event")
                    except (json.JSONDecodeError, ValueError):
                        event = {"type": "worker_output", "detail": line.strip()[:4096]}
                    self.record(event)
                proc.stdout.close()
                code = proc.wait()
                with self.lock:
                    self.process = None
                if not self.stop.is_set():
                    self.record({"type":"worker_exit","detail":f"Worker exited ({code}); relaunch in 30 seconds"})
            except Exception as exc:
                print(f"Worker supervision failed: {exc}",file=sys.stderr,flush=True)
                # Fail the supervisor rather than silently running without persistent logging.
                os._exit(1)
            if self.stop.wait(30):
                break

    def shutdown(self):
        self.stop.set()
        with self.lock:
            if self.process and self.process.poll() is None:
                self.process.terminate()

    def overview(self):
        with self.lock:
            state = dict(self.state)
        since = stamp(utcnow() - dt.timedelta(hours=24))
        with self.db() as db:
            counts = dict(db.execute("SELECT type,count(*) FROM events WHERE time>=? GROUP BY type",(since,)).fetchall())
            prior = db.execute(f"SELECT time,type FROM events WHERE time<? AND type IN ({','.join('?' for _ in STATE_TYPES)}) ORDER BY time DESC,id DESC LIMIT 1",(since,*STATE_TYPES)).fetchone()
            changes = db.execute(f"SELECT time,type FROM events WHERE time>=? AND type IN ({','.join('?' for _ in STATE_TYPES)}) ORDER BY time,id",(since,*STATE_TYPES)).fetchall()
        return {"version":VERSION,"site":self.args.site,"host":socket.gethostname(),
                "broker":f"{self.args.host}:{self.args.port}","server_time":stamp(),
                "monitor_started":self.started,"state":state,"counts":counts,
                "timeline":[dict(x) for x in ([prior] if prior else [])+list(changes)],
                "retention_days":self.args.retention_days,"ip_interval":self.args.ip_interval}

    def query(self, params, limit=None):
        clauses=[]; values=[]
        for key,op,field in (("from",">=","time"),("to","<","time")):
            value=params.get(key,[""])[0]
            if value:
                value=stamp(parse_time(value + "T00:00:00Z" if len(value)==10 else value))
                if key=="to":
                    value=stamp(parse_time(value)+dt.timedelta(days=1))
                clauses.append(f"{field}{op}?");values.append(value)
        kind=params.get("type",[""])[0]
        if kind and kind!="all":
            clauses.append("type=?");values.append(kind)
        search=params.get("q",[""])[0][:200]
        if search:
            clauses.append("(detail LIKE ? OR public_ip LIKE ? OR client_id LIKE ?)")
            values.extend(["%"+search+"%"]*3)
        sql="SELECT id,"+",".join(FIELDS)+",classification,raw FROM events"
        if clauses: sql+=" WHERE "+" AND ".join(clauses)
        sql+=" ORDER BY time DESC,id DESC"
        if limit is not None:
            sql+=" LIMIT ? OFFSET ?";values.extend([limit,max(0,int(params.get("offset",["0"])[0]))])
        db=self.db()
        try:
            for row in db.execute(sql,values):
                yield dict(row)
        finally:
            db.close()


def handler_for(monitor, page):
    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def send(self, content, content_type, status=200):
            self.send_response(status)
            self.send_header("Content-Type",content_type)
            self.send_header("Content-Length",str(len(content)))
            self.send_header("Cache-Control","no-store")
            self.send_header("X-Content-Type-Options","nosniff")
            self.send_header("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src 'self'; frame-ancestors 'none'")
            self.end_headers()
            self.wfile.write(content)

        def do_GET(self):
            parsed=urllib.parse.urlsplit(self.path)
            params=urllib.parse.parse_qs(parsed.query)
            try:
                if parsed.path=="/":
                    self.send(page,"text/html; charset=utf-8")
                elif parsed.path=="/api/status":
                    self.send(json.dumps(monitor.overview()).encode(),"application/json")
                elif parsed.path=="/api/events":
                    records=list(monitor.query(params,500))
                    for record in records: record.pop("raw",None)
                    self.send(json.dumps(records).encode(),"application/json")
                elif parsed.path in ("/export.csv","/export.ndjson"):
                    # Advance generator before sending headers to catch invalid filters.
                    rows=iter(monitor.query(params))
                    first=next(rows,None)
                    self.send_response(200)
                    is_csv=parsed.path.endswith(".csv")
                    self.send_header("Content-Type","text/csv; charset=utf-8" if is_csv else "application/x-ndjson; charset=utf-8")
                    self.send_header("Content-Disposition",f'attachment; filename="livemasjid-events.{"csv" if is_csv else "ndjson"}"')
                    self.send_header("Cache-Control","no-store")
                    self.end_headers()
                    fields=("id",)+FIELDS+("classification",)
                    def csvline(row):
                        buffer=io.StringIO()
                        csv.writer(buffer).writerow(row)
                        return buffer.getvalue().encode()
                    if is_csv: self.wfile.write(csvline(fields))
                    def write_row(row):
                        # Prefix formula-like strings to prevent spreadsheet formula injection.
                        def safe(x):
                            return "'"+x if isinstance(x,str) and x.startswith(("=","+","-","@","\t","\r")) else x
                        line=csvline(safe(row.get(x)) for x in fields) if is_csv else (row["raw"]+"\n").encode()
                        self.wfile.write(line)
                    if first: write_row(first)
                    for row in rows: write_row(row)
                else:
                    self.send(b"Not found","text/plain",404)
            except (ValueError, OverflowError):
                self.send(b"Invalid filter","text/plain",400)
            except (BrokenPipeError,ConnectionResetError):
                pass
            except Exception as exc:
                print(f"HTTP error: {exc}",file=sys.stderr,flush=True)
                self.send(b"Internal error","text/plain",500)
    return Handler


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--site",default=os.environ.get("MONITOR_SITE",socket.gethostname()))
    parser.add_argument("--host",default="livemasjid.com")
    parser.add_argument("--port",type=int,default=1883)
    parser.add_argument("--bind",default=os.environ.get("MONITOR_BIND","127.0.0.1"))
    parser.add_argument("--web-port",type=int,default=int(os.environ.get("MONITOR_WEB_PORT","8765")))
    parser.add_argument("--data-dir",default=os.environ.get("MONITOR_DATA_DIR","./data"))
    parser.add_argument("--worker",default=os.environ.get("MONITOR_WORKER",str(Path(__file__).resolve().parent/"bin"/"livemasjid-mqtt-probe-amd64")))
    parser.add_argument("--retention-days",type=int,default=int(os.environ.get("MONITOR_RETENTION_DAYS","90")))
    parser.add_argument("--ip-interval",type=int,default=int(os.environ.get("MONITOR_IP_INTERVAL","300")),help="Seconds; 0 disables independent public IP lookup")
    parser.add_argument("--ip-url",default=os.environ.get("MONITOR_IP_URL","https://api64.ipify.org"))
    parser.add_argument("--events",action="store_true",help="Record each MQTT topic/payload (not needed for connectivity)")
    args=parser.parse_args()
    if args.retention_days<1 or args.ip_interval<0 or (args.ip_interval and args.ip_interval<60):
        parser.error("retention must be >=1 day, IP interval 0 or >=60 seconds")
    if not (1<=args.port<=65535 and 1<=args.web_port<=65535):
        parser.error("ports must be 1–65535")
    if not os.access(args.worker,os.X_OK):
        parser.error("worker missing or non-executable: "+args.worker)
    os.umask(0o077)
    monitor=Monitor(args)
    monitor.prune()
    page=(Path(__file__).resolve().parent/"index.html").read_bytes()
    server=ThreadingHTTPServer((args.bind,args.web_port),handler_for(monitor,page))
    server.daemon_threads=True
    def stop(*_):
        monitor.shutdown()
        threading.Thread(target=server.shutdown,daemon=True).start()
    signal.signal(signal.SIGTERM,stop)
    signal.signal(signal.SIGINT,stop)
    worker=threading.Thread(target=monitor.worker_loop,daemon=True)
    worker.start()
    print(f"Dashboard: http://{args.bind}:{args.web_port} | database: {monitor.path}",flush=True)
    try:
        server.serve_forever()
    finally:
        monitor.shutdown()
        worker.join(timeout=10)
        with monitor.lock:
            if monitor.process and monitor.process.poll() is None:
                monitor.process.kill()
        server.server_close()

if __name__=="__main__":
    main()
