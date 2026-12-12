import { formatTime } from "../../lib/format";
import type { TranscriptLine } from "../../types";

function TranscriptRow({ line }: { line: TranscriptLine }) {
  return (
    <article className="grid gap-0.5 rounded-md bg-white/5 px-2.5 py-1.5">
      <time className="text-[9px] font-bold tabular-nums tracking-wide text-blue-400 uppercase">
        {formatTime(line.startMs)} – {formatTime(line.endMs)}
      </time>
      <p className="text-[13px] leading-5 text-white/90">{line.text}</p>
    </article>
  );
}

export default TranscriptRow;
