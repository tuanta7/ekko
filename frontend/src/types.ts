export type Phase = "idle" | "starting" | "recording" | "transcribing" | "stopping" | "stopped";

export type SessionState = {
  sessionID: string;
  phase: Phase;
  status: string;
  error: string;
};

export type TranscriptLine = {
  id: number;
  text: string;
  startMs: number;
  endMs: number;
};
