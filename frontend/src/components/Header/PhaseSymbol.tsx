import { AlertCircle, Circle, LoaderCircle } from "lucide-react";

import type { Phase } from "../../types";

function PhaseSymbol({ phase, error }: { phase: Phase; error: boolean }) {
  if (error) {
    return <AlertCircle size={13} className="shrink-0 text-red-400" />;
  }

  switch (phase) {
    case "recording":
      return (
        <span className="wave" aria-hidden="true">
          <i />
          <i />
          <i />
          <i />
        </span>
      );
    case "transcribing":
      return <LoaderCircle size={13} className="shrink-0 animate-spin" />;
    case "starting":
    case "stopping":
      return <LoaderCircle size={13} className="shrink-0 animate-spin opacity-60" />;
    case "stopped":
      return null;
    default:
      return <Circle size={13} className="shrink-0 opacity-50" />;
  }
}

export default PhaseSymbol;
