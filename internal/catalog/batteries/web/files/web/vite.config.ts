import { readFileSync } from "node:fs";
import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The Go server's address, read the way scripts/dev.sh loads it: the
// environment, then ../.env, then ../.env.example.
function apiTarget(): string {
  let addr = process.env.HTTP_ADDR;
  for (const name of [".env", ".env.example"]) {
    if (addr) break;
    try {
      const line = readFileSync(path.resolve(import.meta.dirname, "..", name), "utf8")
        .split("\n")
        .find((l) => l.startsWith("HTTP_ADDR="));
      addr = line?.slice("HTTP_ADDR=".length).trim().replace(/^["']|["']$/g, "");
    } catch {
      // A missing file just falls through to the next source.
    }
  }
  const [host, port] = (addr || "127.0.0.1:8080").split(/:(?=\d+$)/);
  return `http://${!host || host === "0.0.0.0" || host === "[::]" ? "127.0.0.1" : host}:${port}`;
}

export default defineConfig({
  // The router plugin regenerates src/routeTree.gen.ts from src/routes; it must run before react().
  plugins: [tanstackRouter({ target: "react" }), react(), tailwindcss()],
  resolve: { alias: { "@": path.resolve(import.meta.dirname, "src") } },
  // Same origin in development too: keep the browser's Host so session
  // cookies and cross-origin protection behave as in production.
  server: { proxy: { "/api": { target: apiTarget(), changeOrigin: false } } },
});
