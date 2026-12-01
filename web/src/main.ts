import { createApp } from "vue";
import { createPinia } from "pinia";
import { vLoading } from "@veltra/desktop";
import "@veltra/styles/normalize";
import "@veltra/styles/transitions";

import App from "./App.vue";
import router from "./router";
import { setOnAuthExpired } from "./api/http";
import { useAuthStore } from "./stores/auth";
import { initTheme } from "./composables/use-theme";

// loadTheme writes html[data-theme] and data-glass per theme family; Veltra injects component CSS vars from it.
// Restore the user's last theme from localStorage (default: Veltra guochaoTheme with light sidebar and frosted glass).
initTheme();

const app = createApp(App);
const pinia = createPinia();

app.use(pinia);
app.use(router);

// Directives are not components; register v-loading on the app.
app.directive("loading", vLoading);

setOnAuthExpired(() => {
  const auth = useAuthStore();
  auth.clearSession();
  if (router.currentRoute.value.name !== "login") {
    void router.replace({ name: "login" });
  }
});

app.mount("#app");
