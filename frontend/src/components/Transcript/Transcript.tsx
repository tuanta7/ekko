import type { RefObject } from "react";

import type { TranscriptLine } from "../../types";
import LiveRow from "./LiveRow";
import TranscriptRow from "./TranscriptRow";

type TranscriptProps = {
  lines: TranscriptLine[];
  partial: TranscriptLine | null;
  text: string;
  active: boolean;
  error: string;
  scrollRef: RefObject<HTMLDivElement | null>;
};

function Transcript({ lines, partial, text, active, error, scrollRef }: TranscriptProps) {
  return (
    <div ref={scrollRef} className="transcript-scroll relative z-10 min-h-0 flex-1 overflow-y-auto">
      <div className="grid gap-1.5 p-2">
        {lines.map((line) => (
          <TranscriptRow key={line.id} line={line} />
        ))}
        {(error || partial || active) && <LiveRow partial={partial} text={text} error={error} />}
      </div>
    </div>
  );
}

export default Transcript;
