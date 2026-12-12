import type { Phase } from "../types";

const labels: Record<Phase, string> = {
  idle: "Idle",
  starting: "Starting",
  recording: "Recording",
  transcribing: "Transcribing",
  stopping: "Stopping",
  stopped: "Stopped",
};

export function labelPhase(phase: Phase): string {
  return labels[phase];
}

export function isActive(phase: Phase): boolean {
  return phase === "starting" || phase === "recording" || phase === "transcribing" || phase === "stopping";
}
