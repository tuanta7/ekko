import type { ReactNode } from "react";

type IconButtonProps = {
  label: string;
  onClick: () => void;
  disabled: boolean;
  children: ReactNode;
};

function IconButton({ label, onClick, disabled, children }: IconButtonProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className="cursor-pointer mono-button grid h-7 w-7 place-items-center rounded-md disabled:cursor-not-allowed disabled:opacity-40"
      title={label}
      aria-label={label}
    >
      {children}
    </button>
  );
}

export default IconButton;
