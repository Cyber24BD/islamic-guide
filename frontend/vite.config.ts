import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";

// Vite config. The dev/preview server binds 127.0.0.1 on the fixed port 9247.
export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9247,
    strictPort: true,
  },
  preview: {
    host: "127.0.0.1",
    port: 9247,
    strictPort: true,
  },
  plugins: [tailwindcss(), svelte(), wails("./bindings")],
  build: {
    target: "es2022",
    chunkSizeWarningLimit: 1200,
  },
});
