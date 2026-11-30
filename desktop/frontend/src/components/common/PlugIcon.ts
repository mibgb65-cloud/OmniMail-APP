import { createElement, type SVGProps } from "react";

export function PlugIcon(props: SVGProps<SVGSVGElement>) {
  return createElement(
    "svg",
    {
      viewBox: "0 0 24 24",
      fill: "none",
      stroke: "currentColor",
      strokeWidth: 1.5,
      strokeLinecap: "round",
      strokeLinejoin: "round",
      "aria-hidden": true,
      ...props,
    },
    createElement("path", {
      d: "M9 3v4m6-4v4M7 7h10v3a5 5 0 0 1-5 5 5 5 0 0 1-5-5V7Zm5 8v6",
    }),
  );
}
