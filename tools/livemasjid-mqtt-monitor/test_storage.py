import argparse
import json
import tempfile
import unittest
from unittest.mock import patch
from monitor import Monitor, classify, stamp, parse_time

class FakeResponse:
    def __init__(self, body):self.body=body
    def __enter__(self):return self
    def __exit__(self,*args):pass
    def read(self,n):return self.body

class StorageTests(unittest.TestCase):
    def test_history_and_ip(self):
        with tempfile.TemporaryDirectory() as tmp:
            args=argparse.Namespace(data_dir=tmp,site="Site test",host="localhost",port=1883,
                                    ip_interval=300,ip_url="https://example.invalid",retention_days=90)
            m=Monitor(args)
            with patch("monitor.urllib.request.urlopen", return_value=FakeResponse(b"192.0.2.1")):
                m.check_ip()
            m.record({"type":"worker_start","client_id":"masjidframe-test","detail":"test"})
            m.record({"type":"attempt","attempt":1,"client_id":"masjidframe-test"})
            m.record({"type":"connected","elapsed_ms":50})
            m.record({"type":"registered","elapsed_ms":20,"messages":1,"status_messages":1})
            self.assertEqual(m.overview()["state"]["status"],"Connected")
            self.assertEqual(m.overview()["counts"]["registered"],1)
            m.record({"type":"disconnected","detail":"EOF","session_ms":1234})
            m.record({"type":"retry","retry_ms":31000,"failures":1})
            s=m.overview()["state"]
            self.assertEqual(s["status"],"Backoff")
            self.assertGreater(parse_time(s["retry_at"]),parse_time(stamp()))
            self.assertEqual(list(m.query({"type":["registered"]},500))[0]["public_ip"],"192.0.2.1")
            with patch("monitor.urllib.request.urlopen",return_value=FakeResponse(b"192.0.2.2")):
                m.check_ip()
            self.assertEqual(list(m.query({"type":["ip_changed"]},500))[0]["public_ip"],"192.0.2.2")
            with patch("monitor.urllib.request.urlopen",side_effect=OSError("test failure")):
                m.check_ip()
            self.assertEqual(m.overview()["state"]["public_ip"],"192.0.2.2")
            self.assertTrue(m.overview()["state"]["ip_error"])
            m.record({"type":"heartbeat","time":"2000-01-01T00:00:00Z"})
            m.prune()
            self.assertEqual(list(m.query({"type":["heartbeat"]},500)),[])
            m2=Monitor(args)
            self.assertEqual(m2.overview()["state"]["public_ip"],"192.0.2.2")
            self.assertEqual(m2.overview()["counts"]["registered"],1)
            self.assertEqual(classify({"type":"connect_error","detail":"dial tcp: lookup host: no such host"}),"DNS failure (reported by MQTT client)")
if __name__=="__main__":unittest.main()
