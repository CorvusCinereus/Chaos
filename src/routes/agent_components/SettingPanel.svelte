<script lang="ts">
  import { invoke } from "@tauri-apps/api/core";
  import { emit, listen } from "@tauri-apps/api/event";
  import { getAllWindows, Window } from "@tauri-apps/api/window";
  import { message } from "@tauri-apps/plugin-dialog";
  import { onMount } from "svelte";

  const { dark } = $props();

  let petWindow: Window | null = $state(null);

  let page = $state(0);
  let petVisible = $state(true);

  let apiKey = $state("");
  let baseUrl = $state("");
  let model = $state("");

  async function switchPet() {
    if (petWindow === null) {
      message("桌宠已退出", { title: "Error", kind: "error" });
      petVisible = false;
      return;
    }
    if (await petWindow?.isVisible()) {
      await invoke("stop_audio");
      await petWindow?.hide();
    } else {
      await petWindow?.show();
    }
  }

  onMount(async () => {
    petWindow = (await getAllWindows()).find((w) => w.label === "pet") ?? null;
    if (petWindow === null) {
      petVisible = false;
    }

    await listen("close-pet", () => {
      petVisible = false;
      petWindow = null;
    });
  });
</script>

<div class="row panel" class:dark>
  <div class="left">
    <button class={page === 0 ? "active" : ""} onclick={() => (page = 0)}>
      基础设置
    </button>
    <button class={page === 1 ? "active" : ""} onclick={() => (page = 1)}>
      模型设置
    </button>
    <button class={page === 2 ? "active" : ""} onclick={() => (page = 2)}>
      桌宠设置
    </button>
  </div>
  <div class="right">
    {#if page === 0}
      <div class="setting-row">
        <span>主题:</span>
        <div
          class="segmented"
          id="segmented"
          role="radiogroup"
          aria-label="主题切换"
        >
          <button
            type="button"
            class="active"
            data-value="light"
            role="radio"
            aria-checked={dark ? "false" : "true"}
            onclick={() => {
              if (dark) {
                emit("change-theme");
              }
            }}
          >
            明
          </button>
          <button
            type="button"
            data-value="dark"
            role="radio"
            aria-checked={dark ? "true" : "false"}
            onclick={() => {
              if (!dark) {
                emit("change-theme");
              }
            }}
          >
            暗
          </button>
        </div>
      </div>
    {:else if page === 1}
      <div class="col">
        <div class="row">
          <span>服务地址</span>
          <input type="text" placeholder="请输入兼容OpenAI的base url" bind:value={baseUrl}>
        </div>
        <div class="row">
          <span>API 密钥</span>
          <input type="password" placeholder="请输入密钥" bind:value={apiKey}>
        </div>
        <div class="row">
          <span>模型</span>
          <input type="text" placeholder="请输入模型名称" bind:value={model}>
        </div>
      </div>
      <button class="save">保存</button>
    {:else if page === 2}
      <div class="setting-row">
        <span>显示桌宠</span>
        <label class="switch">
          <input
            type="checkbox"
            onchange={switchPet}
            bind:checked={petVisible}
          />
          <span class="slider"></span>
        </label>
      </div>
    {/if}
  </div>
</div>

<style>
  .panel {
    /* DeepSeek Harness (dsh) 浅色主题 token */
    --dsw-alias-bg-base: #ffffff;
    --dsw-alias-bg-layer-1: #f6f6f6;
    --dsw-alias-bg-layer-2: #ececec;
    --dsw-alias-border-l1: #e5e7eb;
    --dsw-alias-border-l2: #d6d9de;
    --dsw-alias-label-primary: #151517;
    --dsw-alias-label-secondary: #5c5f66;
    --dsw-alias-label-tertiary: #8b8f96;
    --dsw-alias-interactive-bg-hover: rgba(21, 21, 23, 0.05);
    --dsw-alias-interactive-bg-active: rgba(21, 21, 23, 0.09);
    --dsw-alias-brand-primary: #4d6bfe;
    --dsw-alias-brand-primary-hover: #3f5be0;
    --dsw-focus-ring: rgba(77, 107, 254, 0.35);

    flex: 1;
    min-width: 0;
    min-height: 0;
    box-sizing: border-box;
    display: flex;
    flex-direction: row;
    gap: 24px;
    padding: 20px;
    background: var(--dsw-alias-bg-base);
    color: var(--dsw-alias-label-primary);
    font-family:
      Inter,
      "Segoe UI",
      system-ui,
      -apple-system,
      "PingFang SC",
      "Microsoft YaHei",
      sans-serif;
    font-size: 14px;
    line-height: 1.4;
    user-select: none;
    -webkit-user-select: none;
    color-scheme: light;
    overflow: hidden;
  }

  .panel.dark {
    /* DeepSeek Harness (dsh) 深色主题 token */
    --dsw-alias-bg-base: #151517;
    --dsw-alias-bg-layer-1: #232324;
    --dsw-alias-bg-layer-2: #2c2c2e;
    --dsw-alias-border-l1: #2e2e31;
    --dsw-alias-border-l2: #3f4045;
    --dsw-alias-label-primary: #f9fafb;
    --dsw-alias-label-secondary: #cfd3d6;
    --dsw-alias-label-tertiary: #8b8f96;
    --dsw-alias-interactive-bg-hover: rgba(255, 255, 255, 0.06);
    --dsw-alias-interactive-bg-active: rgba(255, 255, 255, 0.1);
    --dsw-alias-brand-primary: #4d6bfe;
    --dsw-alias-brand-primary-hover: #6781ff;
    --dsw-focus-ring: rgba(77, 107, 254, 0.45);
    color-scheme: dark;
  }

  .panel,
  .panel * {
    box-sizing: border-box;
  }

  .left {
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    width: 160px;
    gap: 4px;
    padding-right: 16px;
    border-right: 1px solid var(--dsw-alias-border-l1);
  }

  .left button {
    width: 100%;
    height: 36px;
    padding: 0 12px;
    border: 1px solid transparent;
    border-radius: 10px;
    background: transparent;
    color: var(--dsw-alias-label-secondary);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    line-height: 1;
    text-align: left;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease,
      color 0.16s ease,
      box-shadow 0.16s ease,
      transform 0.08s ease;
    -webkit-tap-highlight-color: transparent;
  }

  .left button:hover {
    background: var(--dsw-alias-interactive-bg-hover);
    color: var(--dsw-alias-label-primary);
  }

  .left button:active {
    background: var(--dsw-alias-interactive-bg-active);
    transform: scale(0.985);
  }

  .left button.active {
    background: var(--dsw-alias-bg-layer-1);
    border-color: var(--dsw-alias-border-l1);
    color: var(--dsw-alias-label-primary);
    font-weight: 600;
  }

  .left button:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .right {
    display: flex;
    flex-direction: column;
    justify-content: flex-start;
    align-items: stretch;
    flex: 1;
    min-width: 0;
    gap: 16px;
  }

  .col {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-width: 0;
  }

  .col .row {
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 16px;
    min-height: 48px;
    padding: 10px 16px;
    background: var(--dsw-alias-bg-layer-1);
    border: 1px solid var(--dsw-alias-border-l1);
    border-radius: 12px;
    color: var(--dsw-alias-label-primary);
    font-size: 14px;
    font-weight: 500;
  }

  .col .row span {
    flex-shrink: 0;
    min-width: 64px;
    white-space: nowrap;
    color: var(--dsw-alias-label-primary);
  }

  .col .row input {
    flex: 1;
    min-width: 0;
    height: 34px;
    padding: 0 12px;
    border: 1px solid var(--dsw-alias-border-l2);
    border-radius: 9px;
    background: var(--dsw-alias-bg-base);
    color: var(--dsw-alias-label-primary);
    font: inherit;
    font-size: 13px;
    font-weight: 400;
    outline: none;
    user-select: text;
    -webkit-user-select: text;
    transition:
      border-color 0.16s ease,
      box-shadow 0.16s ease,
      background-color 0.16s ease;
  }

  .col .row input::placeholder {
    color: var(--dsw-alias-label-tertiary);
  }

  .col .row input:hover {
    border-color: var(--dsw-alias-label-tertiary);
  }

  .col .row input:focus {
    border-color: var(--dsw-alias-brand-primary);
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .save {
    align-self: flex-end;
    min-width: 96px;
    height: 36px;
    padding: 0 20px;
    border: 1px solid var(--dsw-alias-brand-primary);
    border-radius: 10px;
    background: var(--dsw-alias-brand-primary);
    color: #ffffff;
    font: inherit;
    font-size: 13px;
    font-weight: 600;
    line-height: 1;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease,
      box-shadow 0.16s ease,
      transform 0.08s ease;
    -webkit-tap-highlight-color: transparent;
  }

  .save:hover {
    background: var(--dsw-alias-brand-primary-hover);
    border-color: var(--dsw-alias-brand-primary-hover);
  }

  .save:active {
    transform: scale(0.985);
  }

  .save:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .segmented {
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
    gap: 2px;
    padding: 3px;
    background: var(--dsw-alias-bg-layer-1);
    border: 1px solid var(--dsw-alias-border-l1);
    border-radius: 12px;
  }

  .segmented button {
    min-width: 64px;
    height: 32px;
    padding: 0 14px;
    border: 1px solid transparent;
    border-radius: 9px;
    background: transparent;
    color: var(--dsw-alias-label-secondary);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    line-height: 1;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease,
      color 0.16s ease,
      box-shadow 0.16s ease,
      transform 0.08s ease;
    -webkit-tap-highlight-color: transparent;
  }

  .segmented button:hover {
    background: var(--dsw-alias-interactive-bg-hover);
    color: var(--dsw-alias-label-primary);
  }

  .segmented button:active {
    transform: scale(0.985);
  }

  .segmented button[aria-checked="true"] {
    background: var(--dsw-alias-bg-base);
    border-color: var(--dsw-alias-border-l2);
    color: var(--dsw-alias-label-primary);
    font-weight: 600;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  }

  .panel.dark .segmented button[aria-checked="true"] {
    background: var(--dsw-alias-bg-layer-2);
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3);
  }

  .segmented button:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .setting-row {
    display: flex;
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    min-height: 48px;
    padding: 12px 16px;
    background: var(--dsw-alias-bg-layer-1);
    border: 1px solid var(--dsw-alias-border-l1);
    border-radius: 12px;
    color: var(--dsw-alias-label-primary);
    font-size: 14px;
    font-weight: 500;
  }

  .switch {
    position: relative;
    display: inline-flex;
    flex-shrink: 0;
    width: 40px;
    height: 22px;
    cursor: pointer;
  }

  .switch input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    opacity: 0;
    cursor: pointer;
  }

  .slider {
    position: absolute;
    inset: 0;
    border-radius: 999px;
    background: var(--dsw-alias-bg-layer-2);
    border: 1px solid var(--dsw-alias-border-l2);
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease;
    pointer-events: none;
  }

  .slider::before {
    content: "";
    position: absolute;
    top: 2px;
    left: 2px;
    width: 16px;
    height: 16px;
    border-radius: 50%;
    background: var(--dsw-alias-label-tertiary);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.2);
    transition:
      transform 0.16s ease,
      background-color 0.16s ease;
  }

  .switch input:checked + .slider {
    background: var(--dsw-alias-brand-primary);
    border-color: var(--dsw-alias-brand-primary);
  }

  .switch input:checked + .slider::before {
    background: #ffffff;
    transform: translateX(18px);
  }

  .switch input:focus-visible + .slider {
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }
</style>
