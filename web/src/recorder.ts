// The recorder: cast mode with ?record=<id> (and the token in the URL
// fragment) is opened by the server in a headless browser of its own when an
// AI-voiced run is recorded. The page captures its own tab (the slides with
// their animations), mixes the narration audio in, and uploads the video in
// short chunks while the run plays; see internal/recording. Everything
// uploaded is kept, so a recording that stops early is partial, not lost.

export interface Recorder {
  /** Routes a narration audio element into the recording. */
  addAudio(a: HTMLAudioElement): void;
  /** Ends the recording (after a short tail). partial: it was cut short. */
  finish(partial?: boolean, note?: string): Promise<void>;
}

const TYPES = ["video/mp4;codecs=avc1,opus", "video/mp4", "video/webm;codecs=vp9,opus", "video/webm"];

/** The recording format: MP4 (H.264 and Opus) where the browser can, else WebM. */
export function pickType(supported: (t: string) => boolean): string {
  return TYPES.find((t) => supported(t)) ?? "";
}

export async function startRecorder(id: string, token: string): Promise<Recorder> {
  const api = (path: string) => `/api/recordings/${encodeURIComponent(id)}/${path}`;
  const post = (path: string, body: unknown) =>
    fetch(api(path), { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });

  // The tab itself (the headless browser accepts its own capture without asking).
  const screen = await navigator.mediaDevices.getDisplayMedia({
    video: { width: { ideal: 1920 }, height: { ideal: 1080 }, frameRate: { ideal: 30 } },
    audio: false,
    preferCurrentTab: true,
    selfBrowserSurface: "include",
  } as DisplayMediaStreamOptions);
  // The narration goes through Web Audio into the recording. A silent source
  // keeps the audio track running between lines.
  const ac = new AudioContext();
  const mix = ac.createMediaStreamDestination();
  const quiet = ac.createConstantSource();
  quiet.offset.value = 0;
  quiet.connect(mix);
  quiet.start();
  const stream = new MediaStream([...screen.getVideoTracks(), ...mix.stream.getAudioTracks()]);
  const vs = screen.getVideoTracks()[0]?.getSettings();
  console.info(`[recorder] capturing ${vs?.width}x${vs?.height} (page ${innerWidth}x${innerHeight}), audio ${ac.state}`);

  const type = pickType((t) => MediaRecorder.isTypeSupported(t));
  if (!type) throw new Error("this browser can't record video");
  const ready = await post("ready", { token, mime: type });
  if (!ready.ok) throw new Error(`ready: ${ready.status}`);
  const { maxMs, chunkMs } = (await ready.json()) as { maxMs: number; chunkMs: number };

  // A keyframe every 2 seconds: MP4 is written out a keyframe at a time, and
  // still slides make few frames, so without this the uploads (and what a
  // recording cut short keeps) would lag far behind.
  const rec = new MediaRecorder(stream, {
    mimeType: type,
    videoBitsPerSecond: 3_000_000,
    audioBitsPerSecond: 128_000,
    videoKeyFrameIntervalDuration: 2000,
  } as MediaRecorderOptions);
  const started = performance.now();
  let seq = 0;
  let stopping = false;
  let refused = ""; // the server stopped taking chunks (storage full, recording ended)
  let sending = Promise.resolve();

  const upload = async (blob: Blob, n: number) => {
    for (let attempt = 0; attempt < 4; attempt++) {
      try {
        const r = await fetch(api(`chunk?seq=${n}`), { method: "POST", headers: { "X-Recording-Token": token }, body: blob });
        if (r.ok) return;
        if (r.status === 507 || r.status === 410 || r.status === 403) {
          refused = r.status === 507 ? "stopped at the recordings storage cap" : "the server ended the recording";
          void finish(true, refused);
          return;
        }
      } catch {
        /* the network blinked: try again */
      }
      await new Promise((ok) => setTimeout(ok, 1000 * (attempt + 1)));
    }
  };
  rec.ondataavailable = (e) => {
    if (!e.data.size || refused) return;
    const n = seq++;
    sending = sending.then(() => upload(e.data, n));
  };

  const finish = async (partial = false, note = "") => {
    if (stopping) return;
    stopping = true;
    if (!partial) await new Promise((ok) => setTimeout(ok, 1500)); // the last words and the last slide settle
    const stopped = new Promise((ok) => (rec.onstop = ok));
    if (rec.state !== "inactive") rec.stop();
    await stopped;
    await sending;
    screen.getTracks().forEach((t) => t.stop());
    void ac.close();
    // The server already closed a recording it refused chunks for (except at the storage cap, which it marks itself).
    console.info(`[recorder] finished: ${seq} chunks, partial ${partial}${note ? `, ${note}` : ""}`);
    if (!refused) {
      await post("finish", { token, durationMs: Math.round(performance.now() - started), partial, note }).catch(() => {});
    }
  };

  rec.start(chunkMs || 2000);
  setTimeout(() => void finish(true, "stopped at the longest recording allowed"), maxMs);
  return {
    addAudio(a) {
      ac.createMediaElementSource(a).connect(mix);
      if (ac.state !== "running") void ac.resume();
      console.info(`[recorder] narration audio connected, audio ${ac.state}`);
    },
    finish,
  };
}
