import type { SourceLanguage } from "./translationLanguages";
import type { TranslationMode, TranslationResult } from "./translationTypes";

export interface TranslationBannerViewProps {
  result?: TranslationResult;
  language: SourceLanguage;
  pending: boolean;
  partial: boolean;
  hasTranslation: boolean;
  failed: boolean;
  disabled: boolean;
  completedSegments: number;
  totalSegments: number;
  failedSegments?: number;
  cached: boolean;
  onCancel: () => void;
  error?: string;
  errorCode?: string;
  isSensitiveOverridden: boolean;
  mode: TranslationMode;
  onSetMode: (mode: TranslationMode) => void;
  onRetry: () => void;
  onTranslateAnyway: () => void;
  onRevokeOverride: () => void;
  onOpenSettings: () => void;
}
