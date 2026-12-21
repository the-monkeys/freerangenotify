import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import path from "path";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig(({ mode }) => {
  const docsTest = process.env.FRN_DOCS_TEST === "1";
  const env = docsTest ? {} : loadEnv(mode, process.cwd(), "");
  return {
    envDir: docsTest ? false : undefined,
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: {
        "@": path.resolve(__dirname, "./src"),
      },
    },
    server: {
      // Forward preflights to the API instead of letting the dev server
      // reflect a loopback origin before app-specific rules run.
      cors: false,
      headers: { "Referrer-Policy": "no-referrer", "Cache-Control": "no-store" },
      port: 3000,
      host: "0.0.0.0",
      allowedHosts: true,
      watch: {
        usePolling: process.env.CHOKIDAR_USEPOLLING === "true" || env.CHOKIDAR_USEPOLLING === "true",
        interval: Number(process.env.CHOKIDAR_INTERVAL || env.CHOKIDAR_INTERVAL || 1000),
        ignored: ["**/node_modules/**", "**/.git/**", "**/dist/**"],
      },
      proxy: {
        "/v1": {
          target: process.env.API_PROXY_TARGET || env.API_PROXY_TARGET || env.VITE_API_BASE_URL || "http://localhost:8080",
          changeOrigin: true,
          secure: false,
        },
      },
    },
    preview: { headers: { "Referrer-Policy": "no-referrer", "Cache-Control": "no-store" } },
    build: {
      outDir: "dist",
    },
  }
    ;
});
