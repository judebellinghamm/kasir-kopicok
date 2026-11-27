import tailwindcss from "@tailwindcss/vite";

const backendBaseUrl =
  import.meta.env.BACKEND_BASE_URL || "http://localhost:8080";
const websocketBaseUrl =
  import.meta.env.NUXT_PUBLIC_WEBSOCKET_BASE_URL ||
  backendBaseUrl.replace(/^http/, "ws");

export default defineNuxtConfig({
  compatibilityDate: "2025-07-15",
  css: ["~/assets/css/tailwind.css"],
  devtools: { enabled: false },
  modules: ["shadcn-nuxt", "@pinia/nuxt"],
  runtimeConfig: {
    public: {
      websocketBaseUrl,
    },
  },
  routeRules: {
    "/api/v1/**": {
      proxy: {
        to: `${backendBaseUrl}/api/v1/**`,
        headers: {
          "ngrok-skip-browser-warning": "true",
        },
      },
    },
    "/uploads/**": {
      proxy: {
        to: `${backendBaseUrl}/uploads/**`,
        headers: {
          "ngrok-skip-browser-warning": "true",
        },
      },
    },
  },
  shadcn: {
    prefix: "Ui",
    componentDir: "./components/ui",
  },
  vite: {
    plugins: [tailwindcss()],
  },
});
