import { lightTheme, type UITheme } from "@veltra/styles/theme";

/**
 * Bedrock theme — an ancient-style light palette of rice paper / ink / pine smoke green, same source as the login page.
 * Derived from lightTheme with v2 nav.variants.light so switching sidebar variant to dark does not leak the light background.
 * All global colors are injected via Veltra tokens by loadTheme; do not hard-code palette values in business code.
 */
export const bedrockTheme: UITheme = lightTheme.new({
  color: {
    primary: "#3d6b58", // pine smoke green
  },
  bg: {
    color: {
      bottom: "#f1ede0", // rice paper
      middle: "#f7f4ea",
      top: "#fdfbf4",
      hover: "#e9e2cf",
    },
  },
  "text-color": {
    title: "#2b2a26", // ink
    main: "#403c34",
    second: "#7a7264",
    assist: "#a89f8c",
    placeholder: "#a89f8c",
  },
  border: {
    width: 1,
    color: "#e4dcc8",
    mutedColor: "#d2c8ac",
  },
  radius: {
    small: 4,
    default: 8,
    large: 12,
  },
  nav: {
    // The sidebar foreground scheme comes from nav.variant: light = light bg, dark text (default dark = dark bg, light text).
    // This app's layout flattens the group-nav sidebar onto a rice-paper light bg (layout.vue .app-nav transparent + sidebar bg),
    // so the light variant and a matching light bg must be declared under nav.variants.light.
    variant: "light",
    variants: {
      light: {
        "bg-color": "#f1ede0", // rice-paper base, matching .app-sidebar bg
      },
    },
  },
  shadow: {
    color: "#40362024",
    x: 0,
    y: 4,
    blur: 16,
    spread: -2,
    sm: "0 1px 2px rgba(64, 54, 32, 0.10)",
    lg: "0 8px 24px rgba(64, 54, 32, 0.16), 0 2px 6px rgba(64, 54, 32, 0.08)",
  },
});
