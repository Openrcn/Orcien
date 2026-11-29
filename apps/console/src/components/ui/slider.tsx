"use client";

import * as React from "react";
import { Slider as SliderPrimitive } from "@base-ui/react/slider";
import { cn } from "cn";

/* Scalar single-thumb slider. Multi-thumb ranges are out of scope here. */
function Slider({
  className,
  value,
  onValueChange,
  ...props
}: Omit<
  React.ComponentProps<typeof SliderPrimitive.Root>,
  "value" | "onValueChange"
> & {
  value?: number;
  onValueChange?: (value: number) => void;
}) {
  return (
    <SliderPrimitive.Root
      data-slot="slider"
      value={value}
      onValueChange={(next) => {
        if (!onValueChange) return;
        const single = Array.isArray(next) ? next[0] : next;
        onValueChange(single);
      }}
      className={cn(
        "relative flex w-full touch-none items-center select-none data-disabled:opacity-50",
        className,
      )}
      {...props}
    >
      <SliderPrimitive.Control className="flex h-5 w-full items-center">
        <SliderPrimitive.Track className="relative h-1 w-full grow rounded-full bg-line select-none">
          <SliderPrimitive.Indicator className="h-full rounded-full bg-accent select-none" />
          <SliderPrimitive.Thumb className="size-4 shrink-0 rounded-full border border-line2 bg-card shadow-sm outline-none select-none focus-visible:ring-4 focus-visible:ring-accent/25" />
        </SliderPrimitive.Track>
      </SliderPrimitive.Control>
    </SliderPrimitive.Root>
  );
}

export { Slider };
