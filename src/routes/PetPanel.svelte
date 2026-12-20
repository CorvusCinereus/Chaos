<script lang="ts">
  import { invoke } from "@tauri-apps/api/core";
  import { emit, listen } from "@tauri-apps/api/event";
    import { resolveResource } from "@tauri-apps/api/path";
  import { getCurrentWindow, getAllWindows, Window } from "@tauri-apps/api/window";
  import { message, open } from "@tauri-apps/plugin-dialog";
  import { onMount } from "svelte";

  let petWindow: Window | null = null;
  let playing = true;

  function randomInt(min: number, max: number) {
    return Math.floor(Math.random() * (max - min + 1)) + min;
  }

  async function sing() {
    if (playing) {
      await invoke("stop_audio");
      playing = false;
    } else {
      const file = await open({
        multiple: false,
        directory: false,
        filters: [{name: "Audio Files", extensions: ["mp3", "wav", "flac", "ogg"]}]
      });

      if (file) {
        const res = await invoke<string>("play_audio", {file});
        if (res) {
          await message(res, "Error");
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
    await petWindow?.close();
    await getCurrentWindow().close();
  }

  onMount(async () => {
    petWindow = (await getAllWindows()).find((w) => w.label === "pet")??null;

    await listen("music_finished", () => {
      playing = false;
    });

    const file = await resolveResource(`assets/audio/greet${randomInt(1, 2)}.ogg`);
    await invoke("play_audio", {file});

    await getCurrentWindow().hide();
  });
</script>

<div class="col">
  <button onclick={() => emit("change_gif", "/chaos/gif/sing.gif")}>互动</button>
  <button onclick={sing}>{playing ? "停止" : "唱歌"}</button>
  <button onclick={() => {getCurrentWindow().hide()}}>关闭面板</button>
  <button onclick={onExit}>退出桌宠</button>
</div>

<style>
  .col {
    display: flex;
    flex-direction: column;
  }
</style>