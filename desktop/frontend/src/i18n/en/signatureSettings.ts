import type { signatureSettings as zhSignatureSettings } from "../zh/signatureSettings.ts";

export const signatureSettings = {
  signatureModeRich: "Rich Text",
  signatureModeHtml: "HTML Source",
  signatureRichPlaceholder: "Type or paste your email signature",
  signatureHtmlPlaceholder: "Paste your signature HTML",
  signaturePreviewLabel: "Live Sanitized Preview",
  signaturePreviewEmpty: "Signature preview",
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
