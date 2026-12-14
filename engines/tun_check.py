"""Only the two documentation addresses are routed, on a disposable CI runner."""
import http.server, json, socket, subprocess, threading, time, urllib.request

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"native-tun")
    def log_message(self, *args):
        pass

server=http.server.HTTPServer(("127.0.0.1",0), Handler)
threading.Thread(target=server.serve_forever,daemon=True).start()
settings={"name":"VelaTest","mtu":1400,"gateway":["10.88.0.1/30","fd88::1/126"],
          "autoSystemRoutingTable":["192.0.2.77/32","2001:db8::77/128"],"autoOutboundsInterface":""}
cfg={"inbounds":[{"protocol":"tun","settings":settings}],
     "outbounds":[{"protocol":"freedom","settings":{"redirect":"127.0.0.1:"+str(server.server_port)}}]}
proc=subprocess.Popen(["dist/xray.exe","run","-c","stdin:"],stdin=subprocess.PIPE)
try:
    proc.stdin.write(json.dumps(cfg).encode())
    proc.stdin.close()
    direct=urllib.request.build_opener(urllib.request.ProxyHandler({}))
    for host in ("192.0.2.77","[2001:db8::77]"):
        for i in range(25):
            if proc.poll() is not None: raise RuntimeError("native TUN startup failed")
            try:
                with direct.open("http://"+host+"/",timeout=1) as r:
                    assert r.read()==b"native-tun"
                print("TUN HTTP transfer passed",host)
                break
            except OSError:
                time.sleep(.25)
        else: raise TimeoutError(host)
finally:
    proc.kill()
    proc.wait(10)
    server.shutdown()
