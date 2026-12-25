const css = await Bun.file("/bench/theme.css").bytes();
Bun.serve({
  hostname: "127.0.0.1", port: 8093,
  fetch(req) {
    if (req.method !== "GET" || new URL(req.url).pathname !== "/static/theme.css") {
      return new Response(null, {status: 404});
    }
    return new Response(css, {headers: {"Content-Type": "text/css; charset=utf-8", "Content-Length": String(css.length)}});
  }
});
