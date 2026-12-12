import { Mic } from "lucide-react";

type SourceSelectProps = {
  source: string;
  sources: string[];
  disabled: boolean;
  onChange: (source: string) => void;
};

function SourceSelect({ source, sources, disabled, onChange }: SourceSelectProps) {
  return (
    <div className="relative flex items-center">
      <Mic size={13} className="pointer-events-none absolute left-2 z-10 text-white/50" />
      <select
        id="audio-source"
        value={source}
        onChange={(event) => onChange(event.target.value)}
        disabled={disabled}
        className="cursor-pointer mono-select h-7 w-32 appearance-none rounded-md pl-7 pr-2 outline-none disabled:cursor-not-allowed disabled:opacity-50"
      >
        {sources.length === 0 && <option value="">No source found</option>}
        {sources.map((value) => (
          <option key={value} value={value}>
            {value}
          </option>
        ))}
      </select>
    </div>
  );
}

export default SourceSelect;
