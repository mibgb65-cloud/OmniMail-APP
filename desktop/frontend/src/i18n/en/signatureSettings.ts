import type { signatureSettings as zhSignatureSettings } from "../zh/signatureSettings.ts";

export const signatureSettings = {
  signatureModeRich: "Rich Text",
  signatureModeHtml: "HTML Source",
  signatureRichPlaceholder: "Type your signature or paste text and images",
  signatureHtmlPlaceholder: "Paste your signature HTML",
  signaturePreviewLabel: "Live Sanitized Preview",
  signaturePreviewEmpty: "Signature preview",
  signatureColorLabel: "Text color",
  signatureSizeLabel: "Font size",
  signatureSizeSmall: "Small",
  signatureSizeNormal: "Normal",
  signatureSizeLarge: "Large",
  signatureInsertImage: "Insert image",
  signaturePickImage: "Choose image",
  signatureImageBusy: "Inserting image…",
  signatureImageInvalid: "Choose a valid PNG, JPEG, GIF, WebP or BMP image",
  signatureImageUrlPrompt: "Image URL (http:// or https://)",
  signatureImageUrlPlaceholder: "https://example.com/logo.png",
  signatureImageInvalidUrl: "Only http:// or https:// image URLs are allowed",
  signatureImageConfirmBtn: "Insert image",
  signatureSafeHint:
    "Supports rich formatting and HTML tables/inline styles; scripts and unsafe tags are automatically stripped.",
  saveSignatureLoading: "Saving…",
  saveSignatureSuccess: "Signature saved",
  saveSignatureError: "Failed · Retry",
} satisfies typeof zhSignatureSettings;
