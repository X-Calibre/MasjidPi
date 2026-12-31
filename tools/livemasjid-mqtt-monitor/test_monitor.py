#!/usr/bin/env python3
"""Loopback-only integration test. Never contacts LiveMasjid or an IP lookup service."""
import csv
import io
import json
import os
from pathlib import Path
import socket
import sqlite3
import subprocess
import sys
import tempfile
import threading
import time
import urllib.request

ROOT=Path(__file__).resolve().parent

def recv_exact(conn,n):
    data=b""
    while len(data)<n:
        part=conn.recv(n-len(data))
        if not part: raise EOFError("MQTT packet truncated")
        data+=part
    return data

def packet(conn):
    typ=recv_exact(conn,1)[0]
    length=0; mult=1
    while True:
        b=recv_exact(conn,1)[0];length+=(b&127)*mult
        if not b&128: break
        mult*=128
    return typ,recv_exact(conn,length)

def broker(listener,seen,errors):
    try:
        for i in range(2):
            conn,_=listener.accept()
            with conn:
                conn.settimeout(10)
                typ,p=packet(conn)
                assert typ==0x10 and p[:6]==b"\x00\x04MQTT" and p[6]==4
                assert p[7]&2 and p[8:10]==b"\x00\x3c"
                n=int.from_bytes(p[10:12],"big");cid=p[12:12+n].decode()
                assert cid.startswith("masjidframe-")
                seen.append((time.monotonic(),cid))
                conn.sendall(b"\x20\x02\x00\x00")
                typ,p=packet(conn)
                assert typ==0x82 and p[2:]==b"\x00\x08mounts/#\x00"
                conn.sendall(b"\x90\x03"+p[:2]+(b"\x00" if i==0 else b"\x80"))
                if i==0:
                    msg=b"\x00\x0bmounts/teststarted"
                    conn.sendall(bytes([0x30,len(msg)])+msg)
                    time.sleep(1)
                else:
                    time.sleep(.3)
    except Exception as exc: errors.append(repr(exc))

def get(url): return urllib.request.urlopen(url,timeout=3).read()
def wait_until(f,timeout=10):
    end=time.monotonic()+timeout
    while time.monotonic()<end:
        try:
            result=f()
            if result:return result
        except (OSError,ValueError):pass
        time.sleep(.2)
    raise AssertionError("condition timed out")

def main():
    import platform
    arch="amd64" if platform.machine()=="x86_64" else "arm64"
    with tempfile.TemporaryDirectory() as tmp, socket.socket() as listener, socket.socket() as port:
        listener.bind(("127.0.0.1",0));listener.listen(5);listener.settimeout(45)
        port.bind(("127.0.0.1",0));web=port.getsockname()[1];port.close()
        seen=[];errors=[]
        thread=threading.Thread(target=broker,args=(listener,seen,errors),daemon=True);thread.start()
        cmd=[sys.executable,str(ROOT/"monitor.py"),"--site","Integration test","--host","127.0.0.1",
             "--port",str(listener.getsockname()[1]),"--web-port",str(web),"--ip-interval","0",
             "--data-dir",tmp,"--worker",str(ROOT/"bin"/("livemasjid-mqtt-probe-"+arch))]
        proc=subprocess.Popen(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
        url=f"http://127.0.0.1:{web}"
        try:
            wait_until(lambda: b"LiveMasjid MQTT Monitor" in get(url))
            def rows(): return json.loads(get(url+"/api/events"))
            wait_until(lambda: any(x["type"]=="registered" for x in rows()))
            wait_until(lambda: any(x["type"]=="retry" for x in rows()))
            first=next(x for x in rows() if x["type"]=="retry")
            assert 30000<=first["retry_ms"]<=36000,first
            assert any(x["type"]=="traffic" and x["status_messages"]==1 for x in rows())
            assert json.loads(get(url+"/api/status"))["state"]["status"]=="Backoff"
            wait_until(lambda:any(x["type"]=="subscribe_error" for x in rows()),40)
            wait_until(lambda:len([x for x in rows() if x["type"]=="retry"])>=2)
            second=next(x for x in rows() if x["type"]=="retry")
            assert 60000<=second["retry_ms"]<=72000,second
            assert len(seen)==2 and seen[0][1]==seen[1][1] and 30<=seen[1][0]-seen[0][0]<=40,seen
            assert not errors,errors
            data=list(csv.DictReader(io.StringIO(get(url+"/export.csv?type=registered").decode())))
            assert len(data)==1 and data[0]["type"]=="registered"
            raw=[json.loads(l) for l in get(url+"/export.ndjson?type=retry").splitlines()]
            assert len(raw)==2
            with sqlite3.connect(Path(tmp)/"events.sqlite3") as db:
                assert db.execute("SELECT count(*) FROM events WHERE type='registered'").fetchone()[0]==1
            print("PASS: HTTP, SQLite, CONNECT/CONNACK, SUBACK, traffic, timed retry, same client ID, rejection, next backoff, CSV and NDJSON")
        finally:
            proc.terminate()
            out,_=proc.communicate(timeout=20)
            print(out)
            assert proc.returncode==0,proc.returncode

if __name__=="__main__":main()
