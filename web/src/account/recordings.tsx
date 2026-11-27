// Recordings: AI-voiced presentations recorded as video (Present with AI voice,
// Record presentation). They are kept on the server. Everyone signed in sees
// the recordings of decks they may view; the deck's owner, an admin or
// whoever recorded one may delete it.
import { useEffect, useState } from "preact/hooks";
import { confirmModal } from "../ui/modal";
import { api, Err, Shell } from "./pages";
import { bytes, length } from "./recording-format";

interface Rec {
  id: string;
  deckId: string;
  deckTitle: string;
  username?: string;
  voice?: string;
  status: "recording" | "done" | "partial" | "failed";
  mime: string;
  size: number;
  durationMs: number;
  note?: string;
  createdAt: string;
  deckGone?: boolean;
  canDelete: boolean;
}

interface List {
  recordings: Rec[];
  usedBytes: number;
  limitBytes: number;
  available: boolean;
}

const when = (iso: string) => new Date(iso).toLocaleString(undefined, { year: "numeric", month: "short", day: "numeric", hour: "numeric", minute: "2-digit" });

const STATUS: Record<Rec["status"], string> = { recording: "Recording now", done: "", partial: "Partial", failed: "Failed" };

export function Recordings() {
  const [list, setList] = useState<List | null>(null);
  const [err, setErr] = useState("");
  const load = () =>
    api<List>("GET", "/api/recordings").then(
      (d) => setList(d),
      (x) => setErr((x as Error).message),
    );
  useEffect(() => {
    load();
  }, []);
  // While something is being recorded, its size and status keep changing.
  const busy = list?.recordings.some((r) => r.status === "recording");
  useEffect(() => {
    if (!busy) return;
    const t = setInterval(load, 4000);
    return () => clearInterval(t);
  }, [busy]);

  const remove = async (r: Rec) => {
    if (!(await confirmModal({ title: `Delete the recording of "${r.deckTitle}"?`, message: "The video file is removed from the server for good.", confirm: "Delete recording", danger: true }))) return;
    try {
      await api("DELETE", `/api/recordings/${encodeURIComponent(r.id)}`);
      load();
    } catch (x) {
      setErr((x as Error).message);
    }
  };

  const pct = list && list.limitBytes > 0 ? Math.min(100, (list.usedBytes / list.limitBytes) * 100) : 0;
  return (
    <Shell title="Recordings" wide>
      <p class="acc-lead">
        AI-voiced presentations recorded as video. To make one, open a deck's presenter view, choose <b>Present with AI voice</b> and tick <b>Record presentation</b>.
      </p>
      <Err msg={err} />
      {list && (
        <div class="rec-usage" role="status">
          <span>
            {bytes(list.usedBytes)} used{list.limitBytes > 0 ? ` of ${bytes(list.limitBytes)}` : ""}
          </span>
          {list.limitBytes > 0 && (
            <span class="rec-meter" aria-hidden="true">
              <i style={{ width: `${pct}%` }} class={pct >= 90 ? "full" : ""} />
            </span>
          )}
          {!list.available && <span class="acc-muted">Recording needs Chromium on the server, which this build doesn't have.</span>}
        </div>
      )}
      {list && list.recordings.length === 0 && <p class="acc-muted rec-empty">No recordings yet.</p>}
      {list && list.recordings.length > 0 && (
        <table class="acc-table rec-table">
          <thead>
            <tr>
              <th>Presentation</th>
              <th>Recorded</th>
              <th>Length</th>
              <th>Size</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {list.recordings.map((r) => (
              <tr key={r.id}>
                <td>
                  <b>{r.deckTitle}</b>
                  {STATUS[r.status] && <span class={`acc-tag rec-${r.status}`}>{STATUS[r.status]}</span>}
                  {r.deckGone && <span class="acc-tag">Deck deleted</span>}
                  <div class="acc-muted">
                    {[r.voice, r.username && `by ${r.username}`, r.status === "partial" || r.status === "failed" ? r.note : ""].filter(Boolean).join(" · ")}
                  </div>
                </td>
                <td class="acc-muted">{when(r.createdAt)}</td>
                <td class="acc-muted">{r.status === "failed" ? "" : length(r.durationMs)}</td>
                <td class="acc-muted">{r.size ? bytes(r.size) : ""}</td>
                <td class="acc-actions">
                  {r.status !== "recording" && r.status !== "failed" && (
                    <a class="acc-link" href={`/api/recordings/${encodeURIComponent(r.id)}/file`} download>
                      Download
                    </a>
                  )}
                  {r.canDelete && r.status !== "recording" && (
                    <button class="acc-link danger" onClick={() => remove(r)}>
                      Delete
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </Shell>
  );
}
