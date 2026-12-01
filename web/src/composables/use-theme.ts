import { ref, watch } from "vue";
import { useConfig } from "@veltra/compositions";
import type { ComponentSize } from "@veltra/utils";
import {
  auroraTheme,
  celadonTheme,
  darkTheme,
  gildedTheme,
  guochaoTheme,
  irisTheme,
  lightTheme,
  loadTheme,
  metalTheme,
  midnightTheme,
  neonTheme,
  newspaperTheme,
  wildTheme,
  type UITheme,
} from "@veltra/styles/theme";

export interface ThemeOption {
  id: string;
  name: string;
  desc: string;
  theme: UITheme;
}

/** Theme registry backed directly by Veltra built-in presets (guochao is default). */
export const THEME_OPTIONS: ThemeOption[] = [
  { id: "guochao", name: "国潮", desc: "绛红绢帛 · 亮", theme: guochaoTheme },
  { id: "light", name: "默认浅色", desc: "清朗简约 · 亮", theme: lightTheme },
  { id: "iris", name: "鸢尾", desc: "云雾柔紫 · 亮", theme: irisTheme },
  { id: "celadon", name: "天青", desc: "汝窑青釉 · 亮", theme: celadonTheme },
  { id: "wild", name: "狂野", desc: "牛皮电光 · 亮", theme: wildTheme },
  { id: "newspaper", name: "报刊", desc: "油墨新闻 · 亮", theme: newspaperTheme },
  { id: "dark", name: "默认深色", desc: "深邃净墨 · 暗", theme: darkTheme },
  { id: "aurora", name: "极光", desc: "冰晶通透 · 暗", theme: auroraTheme },
  { id: "midnight", name: "午夜", desc: "深空靛蓝 · 暗", theme: midnightTheme },
  { id: "neon", name: "霓虹", desc: "品红夜紫 · 暗", theme: neonTheme },
  { id: "gilded", name: "黑金", desc: "曜石香槟 · 暗", theme: gildedTheme },
  { id: "metal", name: "金属", desc: "枪铁熔钢 · 暗", theme: metalTheme },
];

export const DEFAULT_THEME_ID = THEME_OPTIONS[0]!.id;

const THEME_STORAGE_KEY = "bedrock.theme";
const SIZE_STORAGE_KEY = "bedrock.size";
const RADIUS_STORAGE_KEY = "bedrock.radius";
const NAV_VARIANT_STORAGE_KEY = "bedrock.nav-variant";
const GLASS_STORAGE_KEY = "bedrock.glass";

function readStored<T extends string>(key: string, valid: readonly T[], fallback: T): T {
  try {
    const stored = localStorage.getItem(key);
    if (stored && (valid as readonly string[]).includes(stored)) return stored as T;
  } catch {
    // ignore storage errors
  }
  return fallback;
}

function readStoredGlass(): boolean {
  try {
    // Enabled by default; disabled only when explicitly stored as "0".
    return localStorage.getItem(GLASS_STORAGE_KEY) !== "0";
  } catch {
    // ignore storage errors
  }
  return true;
}

/* ── Tunable config: theme / component size / radius / sidebar / frosted glass ── */

export const CURRENT_SIZE_OPTIONS = ["small", "default", "large"] as const;
export type ThemeSize = (typeof CURRENT_SIZE_OPTIONS)[number];

export const CURRENT_RADIUS_OPTIONS = ["sharp", "default", "soft"] as const;
export type RadiusMode = (typeof CURRENT_RADIUS_OPTIONS)[number];

export const CURRENT_NAV_VARIANT_OPTIONS = ["follow", "dark", "light"] as const;
export type NavVariantMode = (typeof CURRENT_NAV_VARIANT_OPTIONS)[number];

export const currentThemeID = ref(
  readStored(
    THEME_STORAGE_KEY,
    THEME_OPTIONS.map((o) => o.id),
    DEFAULT_THEME_ID,
  ),
);
export const currentSize = ref<ComponentSize>(
  readStored(SIZE_STORAGE_KEY, CURRENT_SIZE_OPTIONS, "default"),
);
export const currentRadiusMode = ref<RadiusMode>(
  readStored(RADIUS_STORAGE_KEY, CURRENT_RADIUS_OPTIONS, "default"),
);
export const currentNavVariant = ref<NavVariantMode>(
  readStored(NAV_VARIANT_STORAGE_KEY, CURRENT_NAV_VARIANT_OPTIONS, "light"),
);
export const currentGlass = ref<boolean>(readStoredGlass());

/** Composes the current config into the active theme. */
export function buildEffectiveTheme(): UITheme {
  const option = THEME_OPTIONS.find((o) => o.id === currentThemeID.value) ?? THEME_OPTIONS[0]!;
  let base = option.theme;

  if (currentRadiusMode.value === "sharp") {
    base = base.new({ radius: { small: 0, default: 0, large: 0 } });
  } else if (currentRadiusMode.value === "soft") {
    const r = base.theme.radius;
    base = base.new({ radius: { small: r.small + 2, default: r.default + 6, large: r.large + 8 } });
  }

  if (currentNavVariant.value !== "follow") {
    base = base.withNavVariant(currentNavVariant.value);
  }
  return base;
}

/** Applies config: inject tokens + component size + frosted glass + persistence. */
export function applySettings(transition = true): void {
  loadTheme(buildEffectiveTheme(), { transition, glass: currentGlass.value });
  setConfig({ size: currentSize.value });
  persistSettings();
}

function persistSettings(): void {
  try {
    localStorage.setItem(THEME_STORAGE_KEY, currentThemeID.value);
    localStorage.setItem(SIZE_STORAGE_KEY, currentSize.value);
    localStorage.setItem(RADIUS_STORAGE_KEY, currentRadiusMode.value);
    localStorage.setItem(NAV_VARIANT_STORAGE_KEY, currentNavVariant.value);
    localStorage.setItem(GLASS_STORAGE_KEY, currentGlass.value ? "1" : "0");
  } catch {
    // ignore storage errors
  }
}

const { setConfig } = useConfig();

/** Any config change takes effect immediately. */
watch([currentThemeID, currentSize, currentRadiusMode, currentNavVariant, currentGlass], () =>
  applySettings(),
);

/** Restores the user's last config at startup without playing the view-transition ripple. */
export function initTheme(): void {
  applySettings(false);
}

/** Restores everything to defaults (theme=guochao, size=default, radius=default, sidebar=light, glass=true). */
export function resetThemeSettings(): void {
  currentThemeID.value = DEFAULT_THEME_ID;
  currentSize.value = "default";
  currentRadiusMode.value = "default";
  currentNavVariant.value = "light";
  currentGlass.value = true;
  applySettings();
}
