<script lang="ts">
  import { invoke } from "@tauri-apps/api/core";
  import { emit, listen } from "@tauri-apps/api/event";
  import { resolveResource } from "@tauri-apps/api/path";
  import {
    getCurrentWindow,
    getAllWindows,
    Window,
  } from "@tauri-apps/api/window";
  import { message, open } from "@tauri-apps/plugin-dialog";
  import { onMount } from "svelte";

  let { dark } = $props();

  let petWindow: Window | null = null;
  let playing = $state(true);

  async function sing() {
    if (playing) {
      await invoke("stop_audio");
      playing = false;
    } else {
      const file = await open({
        multiple: false,
        directory: false,
        filters: [
          { name: "Audio Files", extensions: ["mp3", "wav", "flac", "ogg"] },
        ],
      });

      if (file) {
        const res = await invoke<string>("play_audio", { file });
        if (res) {
          await message(res, "Error");
          await emit("change_gif", "/chaos/gif/embarrassed.gif");
        } else {
          playing = true;
          emit("change_gif", "/chaos/gif/sing.gif");
          await getCurrentWindow().hide();
        }
      }
    }
  }

  async function onExit() {
    await invoke("stop_audio");
    await emit("close-pet");
    await petWindow?.close();
    await getCurrentWindow().close();
  }

  async function onInteract() {
    const index = await invoke<number>("get_rand", { min: 1, max: 15 });
    switch (index) {
      case 1:
      case 5:
        await emit("change_gif", "/chaos/gif/drink.gif");
        break;
      case 7:
      case 9:
        await emit("change_gif", "/chaos/gif/money.gif");
        break;
      case 13:
        await emit("change_gif", "/chaos/gif/angry.gif");
        break;
      case 3:
        await emit("change_gif", "/chaos/gif/worry.gif");
        break;
      default:
        await emit("change_gif", "/chaos/gif/magic.gif");
        break;
    }
    const file = await resolveResource(
      `assets/audio/General Greeting ${index}.ogg`,
    );
    await invoke("play_audio", { file });

    playing = true;

    await getCurrentWindow().hide();
  }

  async function onSendGift() {
    const file = await resolveResource(
      `assets/audio/gift${await invoke("get_rand", { min: 1, max: 2 })}.ogg`,
    );
    await emit("change_gif", "/chaos/gif/drink.gif");
    await invoke("play_audio", { file });

    playing = true;

    await getCurrentWindow().hide();
  }

  onMount(async () => {
    petWindow = (await getAllWindows()).find((w) => w.label === "pet") ?? null;

    await listen("music_finished", () => {
      playing = false;
    });

    await getCurrentWindow().hide();
  });
</script>

<div class="panel" class:dark>
  <div class="actions">
    {#if !playing}
      <button class="btn secondary" onclick={onInteract}>互动</button>
      <button class="btn secondary" onclick={onSendGift}>送礼物</button>
    {/if}
    <button class="btn secondary" onclick={sing}>
      {playing ? "停止" : "唱歌"}
    </button>
  </div>
  <div class="footer">
    <button
      class="btn ghost"
      onclick={() => {
        getCurrentWindow().hide();
      }}
    >
      关闭面板
    </button>
    <button class="btn danger" onclick={onExit}>退出桌宠</button>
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
    --dsw-alias-interactive-bg-hover: rgba(21, 21, 23, 0.05);
    --dsw-alias-interactive-bg-active: rgba(21, 21, 23, 0.09);
    --dsw-alias-state-error-primary: #c84053;
    --dsw-alias-state-error-bg: rgba(200, 64, 83, 0.08);
    --dsw-alias-state-error-border: rgba(200, 64, 83, 0.28);
    --dsw-focus-ring: rgba(77, 107, 254, 0.35);

    position: fixed;
    inset: 0;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 16px;
    background: var(--dsw-alias-bg-base);
    color: var(--dsw-alias-label-primary);
    border: 1px solid var(--dsw-alias-border-l1);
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
    --dsw-alias-interactive-bg-hover: rgba(255, 255, 255, 0.06);
    --dsw-alias-interactive-bg-active: rgba(255, 255, 255, 0.1);
    --dsw-alias-state-error-primary: #e46876;
    --dsw-alias-state-error-bg: rgba(228, 104, 118, 0.1);
    --dsw-alias-state-error-border: rgba(228, 104, 118, 0.3);
    --dsw-focus-ring: rgba(77, 107, 254, 0.45);
    color-scheme: dark;
  }

  .actions {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .footer {
    margin-top: auto;
    padding-top: 12px;
    border-top: 1px solid var(--dsw-alias-border-l1);
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .btn {
    width: 100%;
    height: 40px;
    padding: 0 14px;
    border: 1px solid transparent;
    border-radius: 10px;
    background: transparent;
    color: var(--dsw-alias-label-primary);
    font: inherit;
    font-weight: 500;
    line-height: 1;
    letter-spacing: 0.01em;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition:
      background-color 0.16s ease,
      border-color 0.16s ease,
      color 0.16s ease,
      box-shadow 0.16s ease,
      transform 0.08s ease;
    -webkit-tap-highlight-color: transparent;
  }

  .btn:hover {
    background: var(--dsw-alias-interactive-bg-hover);
  }

  .btn:active {
    background: var(--dsw-alias-interactive-bg-active);
    transform: scale(0.985);
  }

  .btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .btn.secondary {
    background: var(--dsw-alias-bg-layer-1);
    border-color: var(--dsw-alias-border-l1);
  }

  .btn.secondary:hover {
    background: var(--dsw-alias-bg-layer-2);
    border-color: var(--dsw-alias-border-l2);
  }

  .btn.ghost {
    color: var(--dsw-alias-label-secondary);
  }

  .btn.ghost:hover {
    background: var(--dsw-alias-interactive-bg-hover);
    color: var(--dsw-alias-label-primary);
  }

  .btn.danger {
    background: transparent;
    border-color: var(--dsw-alias-border-l1);
    color: var(--dsw-alias-state-error-primary);
  }

  .btn.danger:hover {
    background: var(--dsw-alias-state-error-bg);
    border-color: var(--dsw-alias-state-error-border);
  }
</style>
