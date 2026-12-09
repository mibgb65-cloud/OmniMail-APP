import type { FormatGlyphName } from "./toolbar/ComposeToolbarDefs";

export type { FormatGlyphName };

const BASE_SVG = {
  width: 14,
  height: 14,
  viewBox: "0 0 16 16",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 1.65,
  strokeLinecap: "round" as const,
  strokeLinejoin: "round" as const,
  "aria-hidden": true,
  focusable: false,
};

export function FormatGlyph({
  name,
  accentColor,
}: {
  name: FormatGlyphName;
  accentColor?: string;
}) {
  switch (name) {
    case "undo":
      return (
        <svg {...BASE_SVG}>
          <path d="M5.5 4.5L2.5 7.5l3 3" />
          <path d="M3 7.5h6.5a3.5 3.5 0 1 1 0 7H7" />
        </svg>
      );
    case "redo":
      return (
        <svg {...BASE_SVG}>
          <path d="M10.5 4.5l3 3-3 3" />
          <path d="M13 7.5H6.5a3.5 3.5 0 1 0 0 7H9" />
        </svg>
      );
    case "bold":
      return (
        <svg {...BASE_SVG} strokeWidth={2}>
          <path d="M4.5 3h4a2.5 2.5 0 0 1 0 5h-4z" />
          <path d="M4.5 8h4.5a2.5 2.5 0 0 1 0 5H4.5z" />
        </svg>
      );
    case "italic":
      return (
        <svg {...BASE_SVG}>
          <path d="M9.8 3H12M4 13h2.2M9.5 3L6.5 13" />
        </svg>
      );
    case "underline":
      return (
        <svg {...BASE_SVG}>
          <path d="M4.5 3v4.5a3.5 3.5 0 0 0 7 0V3" />
          <path d="M3.5 13.5h9" />
        </svg>
      );
    case "strike":
      return (
        <svg {...BASE_SVG}>
          <path d="M2.5 8h11" />
          <path d="M10.8 4.8C10.4 3.7 9.3 3 7.9 3 6.2 3 5 3.9 5 5.2c0 1 .7 1.6 2 2" />
          <path d="M11 10.5c0 1.4-1.3 2.5-3.1 2.5-1.6 0-2.8-.7-3.2-1.8" />
        </svg>
      );
    case "textColor":
      return (
        <svg {...BASE_SVG}>
          <path d="M4.5 10.8L8 3l3.5 7.8M5.7 8.4h4.6" />
          <rect
            x="2.5"
            y="12.3"
            width="11"
            height="2.2"
            rx="0.8"
            fill={accentColor || "currentColor"}
            stroke="none"
          />
        </svg>
      );
    case "highlight":
      return (
        <svg {...BASE_SVG}>
          <path d="M9.8 2.8l3.4 3.4-5.4 5.4H4.4V8.2l5.4-5.4z" />
          <rect
            x="2.5"
            y="12.5"
            width="11"
            height="2"
            rx="0.8"
            fill={accentColor || "#facc15"}
            stroke="none"
          />
        </svg>
      );
    case "alignLeft":
      return (
        <svg {...BASE_SVG}>
          <path d="M2.5 4h11M2.5 7h7.5M2.5 10h11M2.5 13h7.5" />
        </svg>
      );
    case "alignCenter":
      return (
        <svg {...BASE_SVG}>
          <path d="M2.5 4h11M4.2 7h7.6M2.5 10h11M4.2 13h7.6" />
        </svg>
      );
    case "alignRight":
      return (
        <svg {...BASE_SVG}>
          <path d="M2.5 4h11M6 7h7.5M2.5 10h11M6 13h7.5" />
        </svg>
      );
    case "alignJustify":
      return (
        <svg {...BASE_SVG}>
          <path d="M2.5 4h11M2.5 7h11M2.5 10h11M2.5 13h11" />
        </svg>
      );
    case "ul":
      return (
        <svg {...BASE_SVG}>
          <circle cx="3" cy="4" r="1" fill="currentColor" stroke="none" />
          <circle cx="3" cy="8" r="1" fill="currentColor" stroke="none" />
          <circle cx="3" cy="12" r="1" fill="currentColor" stroke="none" />
          <path d="M6 4h7.5M6 8h7.5M6 12h7.5" />
        </svg>
      );
    case "ol":
      return (
        <svg {...BASE_SVG}>
          <path
            d="M2.5 3.5h1v2.5M2.5 6h2M2.5 9.5h2l-2 2.5h2"
            strokeWidth={1.35}
          />
          <path d="M6.5 4h7M6.5 8h7M6.5 12h7" />
        </svg>
      );
    case "quote":
      return (
        <svg {...BASE_SVG}>
          <path d="M3 4v8" strokeWidth={2.2} />
          <path d="M6.5 5h6.5M6.5 8h5.5M6.5 11h4.5" />
        </svg>
      );
    case "code":
      return (
        <svg {...BASE_SVG}>
          <path d="M5.5 4.5L2.5 8l3 3.5M10.5 4.5L13.5 8l-3 3.5M9 3.5l-2 9" />
        </svg>
      );
    case "codeBlock":
      return (
        <svg {...BASE_SVG}>
          <rect x="2" y="2.5" width="12" height="11" rx="2" strokeWidth={1.4} />
          <path d="M6 6.2L4.2 8 6 9.8M10 6.2L11.8 8 10 9.8" />
        </svg>
      );
    case "hr":
      return (
        <svg {...BASE_SVG}>
          <path d="M2 8h12" strokeWidth={1.9} />
        </svg>
      );
    case "clear":
      return (
        <svg {...BASE_SVG}>
          <path d="M3.5 3.5h9M8 3.5L6.5 12.5M3 13l10-10" />
        </svg>
      );
    case "link":
      return (
        <svg {...BASE_SVG}>
          <path d="M6.5 9.5l3-3" />
          <path d="M8.5 5l1.3-1.3a2.4 2.4 0 0 1 3.4 3.4L11.8 8.5" />
          <path d="M7.5 11l-1.3 1.3a2.4 2.4 0 0 1-3.4-3.4L4.2 7.5" />
        </svg>
      );
    case "chevronDown":
      return (
        <svg {...BASE_SVG} width={11} height={11}>
          <path d="M4.5 6.5L8 10l3.5-3.5" />
        </svg>
      );
  }
}
