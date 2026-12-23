import { render } from "svelte/server";
import App from "../build/App.js";

type Product = { name: string; price: string };

const products: Product[] = Array.from({ length: 100 }, (_, index) => ({
  name: `Product ${index}`,
  price: `${(index % 9) + 1}.00 €`,
}));

const securityHeaders = {
  "Content-Security-Policy": "default-src 'self'",
  "X-Content-Type-Options": "nosniff",
};

function document(body: string): string {
  return `<!DOCTYPE html>
<html lang="de" dir="ltr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Bench</title>
<meta name="description" content="Benchmark page with one hundred products.">
</head>
<body>${body}</body>
</html>
`;
}

function renderPage(): string {
  const { body } = render(App, { props: { products } });
  return document(body);
}

const cached = renderPage();
const port = Number(process.env.PORT ?? "8093");

Bun.serve({
  hostname: "0.0.0.0",
  port,
  fetch(request) {
    const url = new URL(request.url);
    if (request.method !== "GET" && request.method !== "HEAD") {
      return new Response("Method Not Allowed", { status: 405 });
    }
    if (url.pathname === "/") {
      return new Response(cached, {
        headers: {
          ...securityHeaders,
          "Cache-Control": "public, max-age=60",
          "Content-Type": "text/html; charset=utf-8",
        },
      });
    }
    if (url.pathname === "/dyn") {
      return new Response(renderPage(), {
        headers: {
          ...securityHeaders,
          "Cache-Control": "private, no-store",
          "Content-Type": "text/html; charset=utf-8",
        },
      });
    }
    return new Response("Not Found", { status: 404 });
  },
});

console.log(`svelte-bun listening on http://localhost:${port}`);
