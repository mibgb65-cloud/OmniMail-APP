import { createElement, type SVGProps } from "react";

export function CheckCheckIcon(props: SVGProps<SVGSVGElement>) {
  return createElement(
    "svg",
    {
      viewBox: "0 0 24 24",
      fill: "none",
      stroke: "currentColor",
      strokeWidth: 1.8,
      strokeLinecap: "round",
      strokeLinejoin: "round",
      "aria-hidden": true,
      ...props,
    },
    createElement("path", { d: "m2 12 4 4L16 6m-5 8 3 3L23 8" }),
  );
}
