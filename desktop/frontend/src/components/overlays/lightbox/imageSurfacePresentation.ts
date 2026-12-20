import type { ThemeMode } from "../../../types/settings";
import type {
  ImageSurfaceReport,
  LightboxSurfaceChoice,
} from "./imageSurfaceTypes.ts";

export function resolveLightboxPresentation(params: {
  appTheme: ThemeMode;
  manualSurface: LightboxSurfaceChoice | null;
  report: ImageSurfaceReport | undefined;
}): {
  activeChoice: LightboxSurfaceChoice;
  canvasTone: ThemeMode;
  pureDark: boolean;
  matSurface: LightboxSurfaceChoice | null;
  autoHintKind: LightboxSurfaceChoice | null;
} {
  const { appTheme, manualSurface, report } = params;
  const rec = report?.recommendedSurface ?? "none";
  const needsMat = Boolean(report?.hasTransparency || report?.isSmallLogo);

  if (manualSurface === "checker") {
    return {
      activeChoice: "checker",
      canvasTone: appTheme,
      pureDark: false,
      matSurface: "checker",
      autoHintKind: null,
    };
  }
  if (manualSurface === "light") {
    return {
      activeChoice: "light",
      canvasTone: "light",
      pureDark: false,
      matSurface: needsMat ? "light" : null,
      autoHintKind: null,
    };
  }
  if (manualSurface === "dark") {
    return {
      activeChoice: "dark",
      canvasTone: "dark",
      pureDark: true,
      matSurface: null,
      autoHintKind: null,
    };
  }
  if (rec !== "none") {
    return {
      activeChoice: rec,
      canvasTone: appTheme,
      pureDark: false,
      matSurface: rec,
      autoHintKind: report?.hasTransparency ? rec : null,
    };
  }
  if (report?.isSmallLogo) {
    return {
      activeChoice: "light",
      canvasTone: appTheme,
      pureDark: false,
      matSurface: "light",
      autoHintKind: null,
    };
  }
  return {
    activeChoice: appTheme === "light" ? "light" : "dark",
    canvasTone: appTheme,
    pureDark: false,
    matSurface: null,
    autoHintKind: null,
  };
}
