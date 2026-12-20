import { createElement, type SVGProps } from "react";

const outline = {
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 1.5,
  strokeLinecap: "round",
  strokeLinejoin: "round",
  "aria-hidden": true,
} as const;

export function CollapseRightIcon(props: SVGProps<SVGSVGElement>) {
  return createElement(
    "svg",
    { ...outline, ...props },
    createElement("rect", {
      x: 2.25,
      y: 3.75,
      width: 19.5,
      height: 16.5,
      rx: 2.5,
    }),
    createElement("path", { d: "M15.75 4v16M7.5 9l3 3-3 3" }),
  );
}

export function SidebarIcon(props: SVGProps<SVGSVGElement>) {
  return createElement(
    "svg",
    { ...outline, ...props },
    createElement("rect", {
      x: 2.25,
      y: 3.75,
      width: 19.5,
      height: 16.5,
      rx: 3,
    }),
    createElement("path", { d: "M8.5 4v16" }),
  );
}

export function HistoryIcon(props: SVGProps<SVGSVGElement>) {
  return createElement(
    "svg",
    { ...outline, ...props },
    createElement("path", {
      d: "M3 5v5h5M3.4 10a9 9 0 1 1 .5 5.5M12 7.5V12l3 2",
    }),
  );
}
