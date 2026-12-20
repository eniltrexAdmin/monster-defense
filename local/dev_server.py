"""Local static server for `make local-web`: like `python3 -m http.server`, but tells the
browser not to reuse files without asking, so a normal reload always gets the latest build."""
import functools
import http.server
import sys

port = int(sys.argv[1]) if len(sys.argv) > 1 else 8080
directory = sys.argv[2] if len(sys.argv) > 2 else "."


class NoCacheHandler(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Cache-Control", "no-cache")
        super().end_headers()


handler = functools.partial(NoCacheHandler, directory=directory)
http.server.ThreadingHTTPServer(("", port), handler).serve_forever()
