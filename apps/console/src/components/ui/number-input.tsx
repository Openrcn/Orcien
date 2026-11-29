"use client";

import * as React from "react";
import { ChevronDown, ChevronUp } from "lucide-react";
import { cn } from "cn";

interface NumberInputProps
  extends Omit<React.ComponentProps<"input">, "type" | "onChange" | "value"> {
  /** Controlled value as a string, so callers can keep empty = default. */
  value?: string;
  min?: number;
  max?: number;
  step?: number;
  onValueChange?: (value: string) => void;
}

/** Number of decimal places a step implies (0.05 → 2, 1 → 0). */
export function decimalsOf(step: number | undefined): number {
  if (!step || step <= 0) return 0;
  const text = String(step);
  const dot = text.indexOf(".");
  return dot === -1 ? 0 : text.length - dot - 1;
}

function clamp(value: number, min?: number, max?: number): number {
  if (min !== undefined && value < min) return min;
  if (max !== undefined && value > max) return max;
  return value;
}

/**
 * Number field with built-in steppers: text on the left, up/down stacked on
 * the right. Typing is free-form (empty stays empty = use default); the
 * steppers, arrow keys and blur clamp to min/max.
 */
export function NumberInput({
  value,
  min,
  max,
  step = 1,
  onValueChange,
  className,
  disabled,
  ...props
}: NumberInputProps) {
  const decimals = decimalsOf(step);

  const parsed = (): number | null => {
    if (value === undefined || value.trim() === "") return null;
    const n = Number(value);
    return Number.isFinite(n) ? n : null;
  };

  const bump = (direction: 1 | -1) => {
    const current = parsed();
    // From an empty field, step toward the nearest bound (0 without bounds).
    const base = current ?? (direction === 1 ? (min ?? 0) : (max ?? 0));
    const next = clamp(base + direction * step, min, max);
    onValueChange?.(String(Number(next.toFixed(decimals))));
  };

  return (
    <div
      className={cn(
        "gb-f relative h-11 w-full min-w-0 overflow-hidden rounded-xl text-[13px] text-fg transition",
        className,
      )}
    >
      <input
        type="text"
        inputMode="decimal"
        autoComplete="off"
        spellCheck={false}
        data-slot="number-input"
        value={value ?? ""}
        onChange={(e) => onValueChange?.(e.target.value)}
        onBlur={() => {
          const current = parsed();
          if (current === null) return;
          const bounded = clamp(current, min, max);
          if (bounded !== current) {
            onValueChange?.(String(Number(bounded.toFixed(decimals))));
          }
        }}
        onKeyDown={(e) => {
          if (e.key === "ArrowUp") {
            e.preventDefault();
            bump(1);
          } else if (e.key === "ArrowDown") {
            e.preventDefault();
            bump(-1);
          }
        }}
        disabled={disabled}
        className="h-full w-full bg-transparent pr-9 pl-[15px] text-[13px] text-fg outline-none placeholder:text-mut disabled:cursor-not-allowed disabled:opacity-50"
        {...props}
      />
      <span
        aria-hidden
        className="pointer-events-none absolute inset-y-0 right-7 w-px bg-line"
      />
      <span className="absolute inset-y-0 right-0 flex w-7 flex-col">
        <button
          type="button"
          tabIndex={-1}
          aria-label="Increase"
          disabled={disabled}
          onClick={() => bump(1)}
          className="flex h-1/2 items-center justify-center text-mut transition-colors hover:bg-fg/5 hover:text-fg active:text-accent-t disabled:opacity-40"
        >
          <ChevronUp className="size-3.5" strokeWidth={1.7} />
        </button>
        <button
          type="button"
          tabIndex={-1}
          aria-label="Decrease"
          disabled={disabled}
          onClick={() => bump(-1)}
          className="flex h-1/2 items-center justify-center border-t border-line text-mut transition-colors hover:bg-fg/5 hover:text-fg active:text-accent-t disabled:opacity-40"
        >
          <ChevronDown className="size-3.5" strokeWidth={1.7} />
        </button>
      </span>
    </div>
  );
}
