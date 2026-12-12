import { Play, RefreshCw, Square } from "lucide-react";

import { isActive } from "../../lib/phase";
import type { SessionState } from "../../types";

type RecordButtonProps = {
  session: SessionState;
  canStart: boolean;
  onStart: () => void;
  onStop: () => void;
};

function RecordButton({ session, canStart, onStart, onStop }: RecordButtonProps) {
  if (!isActive(session.phase)) {
    return (
      <button
        type="button"
        onClick={onStart}
        disabled={!canStart}
        className="cursor-pointer mono-button-primary flex h-7 w-7 items-center justify-center rounded-md active:scale-95 disabled:cursor-not-allowed disabled:opacity-40"
        title="Start recording"
        aria-label="Start recording"
      >
        <Play size={12} fill="currentColor" />
      </button>
    );
  }

  const isStarting = session.phase === "starting";
  const isStopping = session.phase === "stopping";
  const pending = isStarting || isStopping;
  const canStop = Boolean(session.sessionID) && (session.phase === "recording" || session.phase === "transcribing");
  const label = isStarting ? "Starting recording" : isStopping ? "Stopping recording" : "Stop recording";

  return (
    <button
      type="button"
      onClick={onStop}
      disabled={!canStop}
      className={`flex cursor-pointer h-7 w-7 items-center justify-center rounded-md disabled:cursor-not-allowed disabled:opacity-50 active:scale-95 ${
        pending ? "mono-button" : "mono-button-primary"
      }`}
      title={label}
      aria-label={label}
    >
      {pending ? <RefreshCw size={12} className="animate-spin" /> : <Square size={12} fill="currentColor" />}
    </button>
  );
}

export default RecordButton;
