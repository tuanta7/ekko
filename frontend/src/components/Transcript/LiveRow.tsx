import { formatTime } from "../../lib/format";
import type { TranscriptLine } from "../../types";

type LiveRowProps = {
  partial: TranscriptLine | null;
  text: string;
  error: string;
};

function LiveRow({ partial, text, error }: LiveRowProps) {
  return (
    <article
      className={`grid gap-0.5 rounded-md px-2.5 py-1.5 ${
        error ? "bg-red-500/15" : partial ? "bg-blue-500/15" : "bg-white/5"
      }`}
      aria-live="polite"
    >
      {partial && (
        <time className="text-[9px] font-bold tabular-nums tracking-wide text-blue-300 uppercase">
          {formatTime(partial.startMs)} – {formatTime(partial.endMs)}
        </time>
      )}
      {text ? (
        <p className={`text-[13px] leading-5 font-medium ${error ? "text-red-200" : "text-white"}`}>{text}</p>
      ) : (
        <span className="dots" aria-label="Waiting for speech">
          <i />
          <i />
          <i />
        </span>
      )}
    </article>
  );
}

export default LiveRow;
