<script lang="ts">
  import { invoke } from "@tauri-apps/api/core";
  import { emit } from "@tauri-apps/api/event";
  import { getCurrentWindow, getAllWindows, Window } from "@tauri-apps/api/window";
  import { message, open } from "@tauri-apps/plugin-dialog";
  import { onMount } from "svelte";

  let petWindow: Window | null = null;
  let singing = false;

  async function sing() {
    if (singing) {
      await invoke("stop_music");
      singing = false;
    } else {
      const file = await open({
        multiple: false,
        directory: false,
        filters: [{name: "Audio Files", extensions: ["mp3", "wav", "flac", "ogg"]}]
      });

      if (file) {
        const res = await invoke<string>("play_music", {file});
        if (res) {
          await message(res, "Error");
        } else {
          singing = true;
          emit("change_gif", "/chaos/gif/sing.gif");
          await getCurrentWindow().hide();
        }
      }
    }
  }

  async function onExit() {
    await invoke("stop_music");
    await petWindow?.close();
    await getCurrentWindow().close();
  }

  onMount(async () => {
    petWindow = (await getAllWindows()).find((w) => w.label === "pet")??null;

    getCurrentWindow().hide();
  });
</script>

<div class="col">
  <button onclick={() => emit("change_gif", "/chaos/gif/sing.gif")}>互动</button>
  <button onclick={sing}>{singing ? "停止" : "唱歌"}</button>
  <button onclick={() => {getCurrentWindow().hide()}}>关闭面板</button>
  <button onclick={onExit}>退出桌宠</button>
</div>

<style>
  .col {
    display: flex;
    flex-direction: column;
  }
</style>