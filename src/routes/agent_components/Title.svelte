<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";
  import { onMount } from "svelte";

  const { dark = false } = $props();

  const window = getCurrentWindow();
  let maximized = $state(false);

  onMount(async () => {
    maximized = await window.isMaximized();
    await window.onResized(async () => {
      maximized = await window.isMaximized();
    });
  });
</script>

<div class="titlebar" class:dark>
  <img class="app-icon" src="/icons/app-icon.png" alt="" draggable="false" />
  <span
    class="app-name"
    onmousedown={(e) => {
      e.preventDefault();
    }}
  >
    Chaos
  </span>
  <div
    class="drag-area"
    role="presentation"
    onmousedown={(e) => {
      e.preventDefault();
      window.startDragging();
    }}
    ondblclick={() => {
      if (maximized) {
        window.unmaximize();
      } else {
        window.maximize();
      }
      maximized = !maximized;
    }}
  ></div>
  <div class="controls">
    <button class="icon-btn" aria-label="最小化" title="最小化" onclick={() => window.minimize()}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <path d="M5 12 H19" />
      </svg>
    </button>
    {#if maximized}
      <button
        class="icon-btn"
        aria-label="还原"
        title="还原"
        onclick={() => {
          window.unmaximize();
          maximized = false;
        }}
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M5 5 H14 V8 H8 V14 H5 Z" />
          <path d="M8 8 H19 V19 H8 Z" />
        </svg>
      </button>
    {:else}
      <button
        class="icon-btn"
        aria-label="最大化"
        title="最大化"
        onclick={() => {
          window.maximize();
          maximized = true;
        }}
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <rect x="5" y="5" width="14" height="14" rx="1.5" />
        </svg>
      </button>
    {/if}
    <button class="icon-btn close" aria-label="关闭" title="关闭" onclick={() => window.close()}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <path d="M5.5 5.5 L18.5 18.5 M18.5 5.5 L5.5 18.5" />
      </svg>
    </button>
  </div>
</div>

<style>
  .titlebar {
    /* DeepSeek Harness (dsh) 浅色主题 token */
    --dsw-alias-bg-base: #ffffff;
    --dsw-alias-bg-layer-1: #f6f6f6;
    --dsw-alias-bg-layer-2: #ececec;
    --dsw-alias-border-l1: #e5e7eb;
    --dsw-alias-label-primary: #151517;
    --dsw-alias-label-secondary: #5c5f66;
    --dsw-alias-interactive-bg-hover: rgba(21, 21, 23, 0.05);
    --dsw-alias-interactive-bg-active: rgba(21, 21, 23, 0.09);
    --dsw-alias-state-error-primary: #c84053;
    --dsw-alias-state-error-bg: rgba(200, 64, 83, 0.1);
    --dsw-focus-ring: rgba(77, 107, 254, 0.35);
    color-scheme: light;

    display: flex;
    flex-direction: row;
    align-items: center;
    flex-shrink: 0;
    height: 38px;
    padding: 0 6px 0 12px;
    background: var(--dsw-alias-bg-base);
    color: var(--dsw-alias-label-primary);
    border-bottom: 1px solid var(--dsw-alias-border-l1);
    font-family: Inter, "Segoe UI", system-ui, -apple-system, "PingFang SC", "Microsoft YaHei", sans-serif;
    font-size: 13px;
    line-height: 1;
    user-select: none;
    -webkit-user-select: none;
    box-sizing: border-box;
    -webkit-tap-highlight-color: transparent;
  }

  .titlebar.dark {
    /* DeepSeek Harness (dsh) 深色主题 token */
    --dsw-alias-bg-base: #151517;
    --dsw-alias-bg-layer-1: #232324;
    --dsw-alias-bg-layer-2: #2c2c2e;
    --dsw-alias-border-l1: #2e2e31;
    --dsw-alias-label-primary: #f9fafb;
    --dsw-alias-label-secondary: #cfd3d6;
    --dsw-alias-interactive-bg-hover: rgba(255, 255, 255, 0.06);
    --dsw-alias-interactive-bg-active: rgba(255, 255, 255, 0.1);
    --dsw-alias-state-error-primary: #e46876;
    --dsw-alias-state-error-bg: rgba(228, 104, 118, 0.1);
    --dsw-focus-ring: rgba(77, 107, 254, 0.45);
    color-scheme: dark;
  }

  .app-icon {
    width: 18px;
    height: 18px;
    border-radius: 4px;
    flex-shrink: 0;
    pointer-events: none;
  }

  .app-name {
    margin: 0 10px 0 8px;
    font-size: 13px;
    font-weight: 600;
    letter-spacing: 0.01em;
    white-space: nowrap;
  }

  .drag-area {
    display: flex;
    flex: 1;
    height: 100%;
    min-width: 0;
  }

  .controls {
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }

  .icon-btn {
    width: 32px;
    height: 28px;
    padding: 0;
    border: none;
    border-radius: 8px;
    background: transparent;
    color: var(--dsw-alias-label-secondary);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      color 0.16s ease,
      box-shadow 0.16s ease;
  }

  .icon-btn svg {
    width: 16px;
    height: 16px;
    display: block;
  }

  .icon-btn:hover {
    background: var(--dsw-alias-interactive-bg-hover);
    color: var(--dsw-alias-label-primary);
  }

  .icon-btn:active {
    background: var(--dsw-alias-interactive-bg-active);
  }

  .icon-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .icon-btn.close:hover {
    background: var(--dsw-alias-state-error-bg);
    color: var(--dsw-alias-state-error-primary);
  }

  .icon-btn.close:active {
    background: var(--dsw-alias-state-error-bg);
    color: var(--dsw-alias-state-error-primary);
  }
</style>
