import { defineConfig } from "vite";
import tailwindcss from "@tailwindcss/vite";
import { resolve } from "node:path";

export default defineConfig({
  plugins: [
    //react(),
    tailwindcss(),
    {
      name: "reload-go-templates",
      enforce: "post",

      handleHotUpdate({ file, server }) {
        if (file.endsWith(".gohtml")) {
          server.ws.send({
            type: "full-reload",
            path: "*",
          });

          return [];
        }
      },
    },
  ],
  base: "/static/",

  resolve: {
    alias: {
      "@": resolve(import.meta.dirname, "src"),
    },
  },

  server: {
    port: 5173,
    strictPort: true,
    cors: {
      origin: /^http:\/\/localhost:\d+$/,
    },
  },

  build: {
    manifest: "manifest.json",
    outDir: "dist",
    rolldownOptions: {
      input: {
        main: resolve(import.meta.dirname, "src/vanilla/main.js"),
        styles: resolve(import.meta.dirname, "styles/styles.css"),
        //catalog: resolve(__dirname, "src/apps/catalog/main.tsx"),
        //profile: resolve(__dirname, "src/apps/profile/main.tsx"),
        //admin: resolve(__dirname, "admin.html"),
      },
    },
  },
});
