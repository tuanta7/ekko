import { useEffect, useRef } from "react";

import Header from "./components/Header";
import Transcript from "./components/Transcript";
import { useSession } from "./hooks/useSession";
import { isActive } from "./lib/phase";

function App() {
  const { session, sources, source, setSource, lines, partial, refreshSources, start, stop, clear } = useSession();
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const frame = requestAnimationFrame(() => {
      const el = scrollRef.current;
      el?.scrollTo({ top: el.scrollHeight, behavior: "smooth" });
    });
    return () => cancelAnimationFrame(frame);
  }, [lines, partial, session.error]);

  return (
    <main className="h-full w-full bg-transparent font-sans text-gray-100 antialiased selection:bg-blue-400/40">
      <section
        className="mono-shell relative flex h-full w-full min-w-0 flex-col overflow-hidden"
        aria-label="Transcription controls"
      >
        <Header
          session={session}
          source={source}
          sources={sources}
          hasTranscript={lines.length > 0 || Boolean(partial)}
          onSourceChange={setSource}
          onClear={clear}
          onRefresh={refreshSources}
          onStart={start}
          onStop={stop}
        />
        <Transcript
          lines={lines}
          partial={partial}
          text={session.error || partial?.text || ""}
          active={isActive(session.phase)}
          error={session.error}
          scrollRef={scrollRef}
        />
      </section>
    </main>
  );
}

export default App;
