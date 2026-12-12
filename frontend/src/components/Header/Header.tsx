import type { CSSProperties } from "react";
import { GripVertical, RefreshCw, Trash2 } from "lucide-react";

import { isActive, labelPhase } from "../../lib/phase";
import type { SessionState } from "../../types";
import IconButton from "./IconButton";
import PhaseSymbol from "./PhaseSymbol";
import RecordButton from "./RecordButton";
import SourceSelect from "./SourceSelect";

type HeaderProps = {
  session: SessionState;
  source: string;
  sources: string[];
  hasTranscript: boolean;
  onSourceChange: (source: string) => void;
  onClear: () => void;
  onRefresh: () => void;
  onStart: () => void;
  onStop: () => void;
};

function Header({
  session,
  source,
  sources,
  hasTranscript,
  onSourceChange,
  onClear,
  onRefresh,
  onStart,
  onStop,
}: HeaderProps) {
  const active = isActive(session.phase);
  const statusText = session.error || session.status || labelPhase(session.phase);

  return (
    <header className="relative z-10 flex h-11 shrink-0 items-center gap-2 px-2.5">
      <div
        className="flex h-7 w-5 cursor-grab items-center justify-center rounded-lg text-white/40 transition hover:bg-white/10 hover:text-white/80 active:cursor-grabbing"
        style={{ "--wails-draggable": "drag" } as CSSProperties}
        title="Drag to move"
      >
        <GripVertical size={14} />
      </div>
      <div
        className={`flex min-w-0 flex-1 items-center ${active ? "text-blue-300" : "text-white/50"}`}
        role="status"
        title={statusText}
      >
        <PhaseSymbol phase={session.phase} error={Boolean(session.error)} />
        <span className="sr-only">{statusText}</span>
      </div>

      <div className="flex shrink-0 items-center gap-2">
        <IconButton label="Clear transcript" onClick={onClear} disabled={!hasTranscript}>
          <Trash2 size={14} />
        </IconButton>
        <IconButton label="Refresh audio sources" onClick={onRefresh} disabled={active}>
          <RefreshCw size={14} />
        </IconButton>
        <SourceSelect source={source} sources={sources} disabled={active} onChange={onSourceChange} />
        <RecordButton session={session} canStart={Boolean(source)} onStart={onStart} onStop={onStop} />
      </div>
    </header>
  );
}

export default Header;
