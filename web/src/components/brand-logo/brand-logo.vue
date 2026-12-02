<template>
  <div class="brand-logo" aria-label="Bedrock 磐石">
    <span class="brand-logo__plate">
      <svg
        class="brand-logo__mark"
        viewBox="0 0 40 40"
        width="26"
        height="26"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
        aria-hidden="true"
      >
        <!-- Stratified load-bearing stone: verdigris slabs + brass seam -->
        <path
          d="M6 28 L20 34 L34 28 L34 22 L20 28 L6 22 Z"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linejoin="round"
          class="brand-logo__verdigris"
        />
        <path
          d="M6 20 L20 26 L34 20 L34 14 L20 20 L6 14 Z"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linejoin="round"
          class="brand-logo__verdigris"
        />
        <path
          d="M6 12 L20 18 L34 12 L28 8 L20 11 L12 8 Z"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linejoin="round"
          class="brand-logo__verdigris"
        />
        <path
          d="M12 8 L20 11 L28 8"
          stroke="currentColor"
          stroke-width="1.2"
          stroke-linecap="round"
          class="brand-logo__brass"
        />
        <path
          d="M20 11 V34"
          stroke="currentColor"
          stroke-width="1"
          stroke-linecap="round"
          opacity="0.55"
          class="brand-logo__brass"
        />
      </svg>
    </span>
    <div class="brand-logo__text">
      <span class="brand-logo__name">BEDROCK</span>
      <span class="brand-logo__sub"
        >磐石<span class="brand-logo__seal" aria-hidden="true">磐</span></span
      >
    </div>
  </div>
</template>

<style scoped lang="scss">
@use "pkg:@veltra/styles/functions" as fn;

.brand-logo {
  display: flex;
  align-items: center;
  gap: 11px;
  min-width: 0;
}

/* The mark sits on its own inset plate so the line art reads as a badge
   instead of floating strokes, and stays legible on both sidebar variants. */
.brand-logo__plate {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 11px;
  color: var(--u-nav-surface-accent, #{fn.use-var(color, primary)});
  background: color-mix(
    in srgb,
    var(--u-nav-surface-accent, #{fn.use-var(color, primary)}) 12%,
    transparent
  );
  border: 1px solid
    color-mix(
      in srgb,
      var(--u-nav-surface-accent, #{fn.use-var(color, primary)}) 22%,
      var(--u-nav-surface-hairline, transparent)
    );
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 14%);
}

.brand-logo__mark {
  display: block;
}

.brand-logo__verdigris {
  color: currentColor;
}

.brand-logo__brass {
  color: color-mix(in srgb, currentColor 62%, #b08a4a);
}

.brand-logo__text {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
  line-height: 1.15;
}

/* Latin eyebrow over the serif wordmark: quiet, tracked out, reads as a seal caption. */
.brand-logo__name {
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.24em;
  color: var(--u-nav-second-color, #{fn.use-var(text-color, second)});
}

.brand-logo__sub {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", serif;
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.14em;
  line-height: 1.2;
  color: var(--u-nav-strong-color, #{fn.use-var(text-color, title)});
}

/* Cinnabar seal, tinted from the sidebar accent so it follows the theme. */
.brand-logo__seal {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 16px;
  height: 16px;
  border-radius: 3px;
  background: color-mix(
    in srgb,
    var(--u-nav-surface-accent, #{fn.use-var(color, primary)}) 88%,
    #b3452e
  );
  color: #f8f3e6;
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", serif;
  font-size: 10.5px;
  font-weight: 700;
  letter-spacing: 0;
  line-height: 1;
  box-shadow: 0 1px 2px rgb(43 42 38 / 22%);
  transform: rotate(3deg) translateY(-1px);
}
</style>
