import { Button } from "../ui/button";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import {
  extractPlainTextFromHtml,
  plainTextToComposeHtml,
  sanitizeSignatureHtml,
} from "../compose/composeRichHtml";
import { SignatureHtmlModePane } from "./SignatureHtmlModePane";
import { SignatureRichToolbar } from "./SignatureRichToolbar";
import { useSignatureImages } from "./useSignatureImages";
import {
  cloneSignatureSelection,
  EMPTY_SIGNATURE_FORMATS,
  execSignatureColor,
  execSignatureFontSize,
  execSignatureFormat,
  execSignatureLink,
  querySignatureActiveFormats,
  type SignatureActiveFormats,
  type SignatureFormatCommand,
} from "./signatureEditorCommands";

export interface SignatureEditorProps {
  editorKey: string;
  signature: string;
  signatureHtml: string;
  imageBusy: boolean;
  onImageBusyChange: (busy: boolean) => void;
  ariaLabel?: string;
  onChange: (next: { signature: string; signatureHtml: string }) => void;
}

function initialHtmlValue(signature: string, signatureHtml: string): string {
  return (
    sanitizeSignatureHtml(signatureHtml) || plainTextToComposeHtml(signature)
  );
}

export function SignatureEditor({
  editorKey,
  signature,
  signatureHtml,
  imageBusy,
  onImageBusyChange,
  ariaLabel,
  onChange,
}: SignatureEditorProps) {
  const { t } = useI18n();
  const [mode, setMode] = useState<"rich" | "html">("rich");
  const [htmlSource, setHtmlSource] = useState(() =>
    initialHtmlValue(signature, signatureHtml),
  );
  const [activeFormats, setActiveFormats] = useState<SignatureActiveFormats>(
    EMPTY_SIGNATURE_FORMATS,
  );
  const [linkOpen, setLinkOpen] = useState(false);
  const [linkInitialText, setLinkInitialText] = useState("");
  const richRef = useRef<HTMLDivElement>(null);
  const savedRangeRef = useRef<Range | null>(null);
  const lastEmittedRef = useRef<string>("");

  useEffect(() => {
    if (mode !== "rich" || !richRef.current) return;
    const incoming = initialHtmlValue(signature, signatureHtml);
    if (incoming !== lastEmittedRef.current || !richRef.current.innerHTML) {
      lastEmittedRef.current = incoming;
      richRef.current.innerHTML = incoming;
    }
  }, [editorKey, mode, signature, signatureHtml]);

  function emitHtml(rawHtml: string) {
    const clean = sanitizeSignatureHtml(rawHtml);
    lastEmittedRef.current = clean;
    onChange({
      signature: extractPlainTextFromHtml(clean),
      signatureHtml: clean,
    });
    return clean;
  }

  function syncFromRichDom() {
    const el = richRef.current;
    if (!el) return;
    setHtmlSource(emitHtml(el.innerHTML));
    setActiveFormats(querySignatureActiveFormats(el));
  }

  const { onPaste, ...imageActions } = useSignatureImages(
    editorKey,
    richRef,
    savedRangeRef,
    syncFromRichDom,
    onImageBusyChange,
  );

  const runCmd = (fn: (el: HTMLDivElement) => void) => {
    if (richRef.current) fn(richRef.current);
    syncFromRichDom();
  };

  const sanitizedPreview = sanitizeSignatureHtml(htmlSource);
  const isEmpty =
    !extractPlainTextFromHtml(sanitizedPreview) &&
    !sanitizedPreview.includes("<img");

  return (
    <div className="sig-editor-shell">
      <div className="sig-editor-header">
        <div className="sig-mode-tabs" role="tablist">
          {(["rich", "html"] as const).map((tab) => (
            <Button
              variant="plain"
              key={tab}
              role="tab"
              aria-selected={mode === tab}
              disabled={imageBusy}
              className={`sig-mode-tab${mode === tab ? " active" : ""}`}
              onClick={() => {
                setLinkOpen(false);
                if (tab === "html") {
                  setHtmlSource(initialHtmlValue(signature, signatureHtml));
                }
                setMode(tab);
              }}
            >
              {t(
                tab === "rich"
                  ? "settings.signatureModeRich"
                  : "settings.signatureModeHtml",
              )}
            </Button>
          ))}
        </div>
        <span className="text-xs text-muted">
          {t(
            imageBusy
              ? "settings.signatureImageBusy"
              : "settings.signatureSafeHint",
          )}
        </span>
      </div>

      {mode === "rich" ? (
        <div className="sig-rich-box">
          <SignatureRichToolbar
            activeFormats={activeFormats}
            linkOpen={linkOpen}
            linkInitialText={linkInitialText}
            onFormat={(cmd: SignatureFormatCommand) =>
              runCmd((el) => execSignatureFormat(el, cmd))
            }
            onTextColor={(hex) => runCmd((el) => execSignatureColor(el, hex))}
            onFontSize={(sz) => runCmd((el) => execSignatureFontSize(el, sz))}
            onOpenLink={() => {
              savedRangeRef.current = cloneSignatureSelection(richRef.current);
              setLinkInitialText(
                savedRangeRef.current?.toString().trim() ?? "",
              );
              setLinkOpen(true);
            }}
            onCloseLink={() => setLinkOpen(false)}
            onConfirmLink={(url, text) => {
              runCmd((el) => execSignatureLink(el, savedRangeRef, url, text));
              setLinkOpen(false);
            }}
            {...imageActions}
          />
          <div
            ref={richRef}
            className="sig-rich-content compose-rich-editor"
            contentEditable
            suppressContentEditableWarning
            role="textbox"
            aria-multiline="true"
            aria-label={ariaLabel}
            data-placeholder={t("settings.signatureRichPlaceholder")}
            data-empty={isEmpty ? "true" : "false"}
            onInput={syncFromRichDom}
            onPaste={onPaste}
            onBlur={() => {
              savedRangeRef.current = cloneSignatureSelection(richRef.current);
            }}
          />
        </div>
      ) : (
        <SignatureHtmlModePane
          ariaLabel={ariaLabel}
          htmlSource={htmlSource}
          sanitizedPreview={sanitizedPreview}
          onChangeSource={(raw) => {
            setHtmlSource(raw);
            emitHtml(raw);
          }}
        />
      )}
    </div>
  );
}
