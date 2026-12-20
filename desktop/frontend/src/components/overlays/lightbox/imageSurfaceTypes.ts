export type LightboxSurfaceChoice = "checker" | "light" | "dark";
export type RecommendedSurface = LightboxSurfaceChoice | "none";

export interface ImageSurfaceReport {
  hasTransparency: boolean;
  transparentRatio: number;
  avgLuminance: number | null;
  isSmallLogo: boolean;
  recommendedSurface: RecommendedSurface;
  corsFallback: boolean;
}
