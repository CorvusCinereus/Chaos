<script lang="ts">
  import { open } from "@tauri-apps/plugin-dialog";

  const { session, dark = false } = $props();
  let workspace = $state("");
  let input = $state<HTMLTextAreaElement>();

  async function chooseWorkspace() {
    const dir = await open({ multiple: false, directory: true });
    workspace = dir ?? workspace;
  }

  function autoResize() {
    if (!input) return;
    input.style.height = "auto";
    input.style.height = `${input.scrollHeight}px`;
  }
</script>

<div class="card background" class:dark>
  <div class="messages"></div>
  <div class="card panel">
    <textarea bind:this={input} oninput={autoResize} placeholder="随便问点什么"></textarea>
    <div class="row">
      <button class="workspace" onclick={chooseWorkspace}>
        {workspace === "" ? "未选择工作目录" : `工作目录: ${workspace}`}
      </button>
      <button class="send">发送</button>
    </div>
  </div>
</div>

<style>
  .background {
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
    flex-direction: column;
    gap: 12px;
    padding: 16px 20px 20px;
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
    line-height: 1.5;
    user-select: none;
    -webkit-user-select: none;
    color-scheme: light;
    overflow: hidden;
  }

  .background.dark {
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

  .background,
  .background * {
    box-sizing: border-box;
  }

  .messages {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }

  .panel {
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 12px;
    background: var(--dsw-alias-bg-layer-1);
    border: 1px solid var(--dsw-alias-border-l1);
    border-radius: 16px;
    transition:
      border-color 0.16s ease,
      box-shadow 0.16s ease;
  }

  .panel:focus-within {
    border-color: var(--dsw-alias-border-l2);
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  textarea {
    width: 100%;
    min-height: 28px;
    max-height: 30vh;
    padding: 0 4px;
    resize: none;
    overflow-y: auto;
    border: none;
    outline: none;
    background: transparent;
    color: var(--dsw-alias-label-primary);
    font: inherit;
    font-size: 14px;
    user-select: text;
    -webkit-user-select: text;
  }

  textarea::placeholder {
    color: var(--dsw-alias-label-tertiary);
  }

  .row {
    flex-shrink: 0;
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 8px;
  }

  button {
    height: 34px;
    padding: 0 12px;
    border: 1px solid transparent;
    border-radius: 10px;
    background: transparent;
    color: var(--dsw-alias-label-primary);
    font: inherit;
    font-size: 13px;
    font-weight: 500;
    line-height: 1;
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

  button:active {
    transform: scale(0.985);
  }

  button:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px var(--dsw-focus-ring);
  }

  .workspace {
    flex: 1;
    min-width: 0;
    justify-content: flex-start;
    color: var(--dsw-alias-label-secondary);
    border-color: var(--dsw-alias-border-l1);
    background: var(--dsw-alias-bg-base);
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .workspace:hover {
    background: var(--dsw-alias-bg-layer-2);
    border-color: var(--dsw-alias-border-l2);
    color: var(--dsw-alias-label-primary);
  }

  .send {
    flex-shrink: 0;
    padding: 0 18px;
    border-color: transparent;
    background: var(--dsw-alias-brand-primary);
    color: #ffffff;
  }

  .send:hover {
    background: var(--dsw-alias-brand-primary-hover);
  }
</style>
