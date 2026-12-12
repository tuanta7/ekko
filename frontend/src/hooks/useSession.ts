import { useEffect, useReducer, useState } from "react";
import { Events } from "@wailsio/runtime";

import { SessionError, SessionFinal, SessionPartial, SessionPhase } from "../../bindings/events";
import { Service } from "../../bindings/github.com/tuanta7/ekko/internal/transcribe";
import type { ErrorEvent, PhaseEvent, TranscriptEvent } from "../../bindings/github.com/tuanta7/ekko/internal/transcribe";

import { isActive, labelPhase } from "../lib/phase";
import type { Phase, SessionState, TranscriptLine } from "../types";

type Action =
  | { type: "sources-requested" }
  | { type: "sources-loaded"; count: number }
  | { type: "sources-failed"; message: string }
  | { type: "start-requested" }
  | { type: "start-resolved"; sessionID: string }
  | { type: "start-failed"; message: string }
  | { type: "stop-requested" }
  | { type: "stop-failed"; message: string }
  | { type: "phase-received"; event: PhaseEvent }
  | { type: "error-received"; event: ErrorEvent };

const initialState: SessionState = { sessionID: "", phase: "idle", status: "Ready", error: "" };

function reducer(state: SessionState, action: Action): SessionState {
  switch (action.type) {
    case "sources-requested":
      return { ...state, error: "" };
    case "sources-loaded":
      if (isActive(state.phase)) {
        return state;
      }
      return { ...state, status: action.count > 0 ? "Ready" : "No audio sources found", error: "" };
    case "sources-failed":
      return { ...state, status: "Audio sources unavailable", error: action.message };
    case "start-requested":
      return { sessionID: "", phase: "starting", status: "Starting recorder", error: "" };
    case "start-resolved":
      if (state.phase === "stopped" || state.phase === "idle") {
        return state;
      }
      return {
        ...state,
        sessionID: action.sessionID,
        phase: state.phase === "starting" ? "recording" : state.phase,
        status: state.phase === "starting" ? "Recording started" : state.status,
      };
    case "start-failed":
      return { sessionID: "", phase: "idle", status: "Unable to start", error: action.message };
    case "stop-requested":
      return { ...state, phase: "stopping", status: "Stopping recorder", error: "" };
    case "stop-failed":
      if (state.phase !== "stopping") {
        return state;
      }
      return { sessionID: "", phase: "idle", status: "Unable to stop", error: action.message };
    case "phase-received": {
      const phase = String(action.event.phase) as Phase;
      if (isOtherSession(state, action.event.sessionID) && state.phase !== "starting") {
        return state;
      }
      if (state.phase === "stopping" && phase !== "stopped") {
        return state;
      }
      return {
        sessionID: phase === "stopped" ? "" : action.event.sessionID || state.sessionID,
        phase,
        status: action.event.message || labelPhase(phase),
        error: state.error,
      };
    }
    case "error-received":
      if (isOtherSession(state, action.event.sessionID)) {
        return state;
      }
      return { ...state, status: "Transcription error", error: action.event.message };
  }
}

function isOtherSession(state: SessionState, sessionID: string): boolean {
  return Boolean(state.sessionID && sessionID && state.sessionID !== sessionID);
}

function toLine(event: TranscriptEvent): TranscriptLine {
  return { id: event.chunkID, text: event.text, startMs: event.startMs, endMs: event.endMs };
}

export function useSession() {
  const [session, dispatch] = useReducer(reducer, initialState);
  const [sources, setSources] = useState<string[]>([]);
  const [source, setSource] = useState("");
  const [lines, setLines] = useState<TranscriptLine[]>([]);
  const [partial, setPartial] = useState<TranscriptLine | null>(null);

  const refreshSources = () => {
    dispatch({ type: "sources-requested" });
    Service.Sources()
      .then((values) => {
        setSources(values);
        setSource((current) => (values.includes(current) ? current : values[0] || ""));
        dispatch({ type: "sources-loaded", count: values.length });
      })
      .catch((err: unknown) => {
        setSources([]);
        setSource("");
        dispatch({ type: "sources-failed", message: String(err) });
      });
  };

  useEffect(refreshSources, []);

  useEffect(() => {
    const off = [
      Events.On(SessionPhase, ({ data }) => {
        dispatch({ type: "phase-received", event: data });
        if (String(data.phase) === "stopped") {
          setPartial(null);
        }
      }),
      Events.On(SessionPartial, ({ data }) => setPartial(toLine(data))),
      Events.On(SessionFinal, ({ data }) => {
        setLines((current) => [...current, toLine(data)]);
        setPartial(null);
      }),
      Events.On(SessionError, ({ data }) => dispatch({ type: "error-received", event: data })),
    ];
    return () => off.forEach((unsubscribe) => unsubscribe());
  }, []);

  const clear = () => {
    setLines([]);
    setPartial(null);
  };

  const start = () => {
    clear();
    dispatch({ type: "start-requested" });
    Service.Start(source)
      .then((sessionID) => dispatch({ type: "start-resolved", sessionID }))
      .catch((err: unknown) => dispatch({ type: "start-failed", message: String(err) }));
  };

  const stop = () => {
    if (!session.sessionID || session.phase === "stopping") {
      return;
    }
    dispatch({ type: "stop-requested" });
    Service.Stop(session.sessionID).catch((err: unknown) => {
      dispatch({ type: "stop-failed", message: String(err) });
    });
  };

  return { session, sources, source, setSource, lines, partial, refreshSources, start, stop, clear };
}
