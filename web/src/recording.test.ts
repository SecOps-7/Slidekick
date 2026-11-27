import { afterEach, describe, expect, it, vi } from "vitest";
import { pickVoice, recordBlocker } from "./voice-picker";
import { pickType } from "./recorder";
import { bytes, length } from "./account/recording-format";

const flush = async () => {
  for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
};

const voices = (recording: { allowed: boolean; reason?: string }) => ({
  providers: [
    { id: "browser", name: "Browser voices (free)", kind: "browser", defaultVoice: "", voices: [], isDefault: false },
    { id: "eleven", name: "ElevenLabs", kind: "elevenlabs", defaultVoice: "v-1", voices: [{ id: "v-1", name: "Aria" }, { id: "v-2", name: "Ben" }], isDefault: true },
  ],
  default: { provider: "eleven", voice: "v-1" },
  recording,
});

const openPicker = async (recording: { allowed: boolean; reason?: string }) => {
  vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify(voices(recording)), { status: 200 })));
  const done = pickVoice("d1");
  await flush();
  const dlg = document.querySelector("dialog")!;
  const select = dlg.querySelector("select")!;
  const box = dlg.querySelector<HTMLInputElement>("input[type=checkbox]")!;
  const hint = dlg.querySelector(".skm-hint")!;
  const pick = (provider: string, voice: string) => {
    select.value = `${provider}\u0000${voice}`;
    select.dispatchEvent(new Event("change"));
  };
  const start = () => dlg.querySelector("form")!.dispatchEvent(new Event("submit", { cancelable: true }));
  return { done, select, box, hint, pick, start, button: dlg.querySelector<HTMLButtonElement>("button[type=submit]")! };
};

describe("Record presentation in the voice picker", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    document.body.replaceChildren();
    localStorage.clear();
  });

  it("is off by default and records when ticked", async () => {
    const p = await openPicker({ allowed: true });
    expect(p.box.checked).toBe(false);
    expect(p.box.disabled).toBe(false);
    expect(p.button.textContent).toBe("Start presenting");
    p.box.checked = true;
    p.box.dispatchEvent(new Event("change"));
    expect(p.button.textContent).toBe("Start and record");
    p.pick("eleven", "v-2");
    p.start();
    expect(await p.done).toEqual({ provider: "eleven", voice: "v-2", record: true });
  });

  it("can't record a browser voice, and says why", async () => {
    const p = await openPicker({ allowed: true });
    p.box.checked = true;
    p.box.dispatchEvent(new Event("change"));
    p.pick("browser", "");
    expect(p.box.disabled).toBe(true);
    expect(p.box.checked).toBe(false);
    expect(p.hint.textContent).toContain("Browser voices can't be recorded");
    p.start();
    expect(await p.done).toEqual({ provider: "browser", voice: "", record: false });
  });

  it("is unavailable to people who may not record the deck", async () => {
    const p = await openPicker({ allowed: false, reason: "Only the deck's owner or an admin can record it." });
    expect(p.box.disabled).toBe(true);
    expect(p.hint.textContent).toBe("Only the deck's owner or an admin can record it.");
  });

  it("explains every reason", () => {
    expect(recordBlocker("elevenlabs", { allowed: true })).toBe("");
    expect(recordBlocker("browser", { allowed: true })).toContain("Browser voices");
    expect(recordBlocker("elevenlabs", undefined)).toContain("isn't available");
  });
});

describe("recording format and sizes", () => {
  it("prefers MP4 (H.264 and Opus), then WebM", () => {
    expect(pickType(() => true)).toBe("video/mp4;codecs=avc1,opus");
    expect(pickType((t) => t.startsWith("video/webm"))).toBe("video/webm;codecs=vp9,opus");
    expect(pickType(() => false)).toBe("");
  });
  it("shows sizes and lengths", () => {
    expect(bytes(1536)).toBe("2 KB");
    expect(bytes(25 * 1024 * 1024)).toBe("25 MB");
    expect(bytes(3.25 * 1024 ** 3)).toBe("3.3 GB");
    expect(length(65_000)).toBe("1:05");
    expect(length(3_729_000)).toBe("1:02:09");
  });
});
