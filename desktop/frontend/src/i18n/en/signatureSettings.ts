import type { signatureSettings as zhSignatureSettings } from "../zh/signatureSettings.ts";

export const signatureSettings = {
  signatureModeRich: "Rich Text",
  signatureModeHtml: "HTML Source",
  signatureRichPlaceholder:
    "Write your signature… supports bold, colors, links, or pasting signature cards.",
  signatureHtmlPlaceholder:
    "Paste HTML signature code (supports <table>, inline styles, links, and https:// images)…",
  signaturePreviewLabel: "Live Sanitized Preview",
  signaturePreviewEmpty:
    "Sanitized HTML signature preview will appear here as you type",
  signatureColorLabel: "Text color",
  signatureSizeLabel: "Font size",
  signatureSizeSmall: "Small",
  signatureSizeNormal: "Normal",
  signatureSizeLarge: "Large",
  signatureInsertImageUrl: "Insert image URL",
  signatureImageUrlPrompt: "Image URL (https://)",
  signatureImageUrlPlaceholder: "https://example.com/logo.png",
  signatureImageInvalidUrl: "Only http:// or https:// image URLs are allowed",
  signatureImageConfirmBtn: "Insert image",
  signatureSafeHint:
    "Supports rich formatting and HTML tables/inline styles; scripts and unsafe tags are automatically stripped.",
  saveSignatureLoading: "Saving…",
  saveSignatureSuccess: "Signature saved",
  saveSignatureError: "Failed · Retry",
} satisfies typeof zhSignatureSettings;
