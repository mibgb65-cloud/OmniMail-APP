import { useEffect, useRef, useState } from "react";
import {
  NATIVE_DRAG_STATE_EVENT,
  observeWailsDropTargetActive,
  subscribeDesktopFileDrops,
  type DesktopFilesDroppedEvent,
  type FileDropTargetKind,
  type NativeDragStateDetail,
} from "../services/fileDropEvents";

export function useNativeFileDropSurface(
  target: FileDropTargetKind,
  onFilesDropped: (
    payload: DesktopFilesDroppedEvent,
    shiftHeld: boolean,
  ) => void,
) {
  const [dropTargetEl, setDropTargetEl] = useState<HTMLDivElement | null>(null);
  const [nativeDragging, setNativeDragging] = useState(false);
  const [nativeShift, setNativeShift] = useState(false);
  const shiftPressedRef = useRef(false);
  const draggingRef = useRef(false);
  const cbRef = useRef(onFilesDropped);

  useEffect(() => {
    cbRef.current = onFilesDropped;
    draggingRef.current = nativeDragging;
  });

  useEffect(
    () =>
      observeWailsDropTargetActive(dropTargetEl, (active) => {
        setNativeDragging(active);
        setNativeShift(active ? shiftPressedRef.current : false);
      }),
    [dropTargetEl],
  );

  useEffect(() => {
    if (typeof window === "undefined") return;
    const onNativeDrag = (ev: Event) => {
      const d = (ev as CustomEvent<NativeDragStateDetail>).detail;
      if (!d) return;
      shiftPressedRef.current = Boolean(d.shift && d.active);
      setNativeShift(Boolean(d.active && d.shift));
      if (!d.active) setNativeDragging(false);
    };
    const onKeyDown = (ev: KeyboardEvent) => {
      if (ev.key === "Shift") {
        shiftPressedRef.current = true;
        if (draggingRef.current) setNativeShift(true);
      }
    };
    const onKeyUp = (ev: KeyboardEvent) => {
      if (ev.key === "Shift") {
        shiftPressedRef.current = false;
        setNativeShift(false);
      }
    };
    const onBlur = () => {
      shiftPressedRef.current = false;
      setNativeShift(false);
    };
    window.addEventListener(NATIVE_DRAG_STATE_EVENT, onNativeDrag);
    window.addEventListener("keydown", onKeyDown);
    window.addEventListener("keyup", onKeyUp);
    window.addEventListener("blur", onBlur);
    return () => {
      window.removeEventListener(NATIVE_DRAG_STATE_EVENT, onNativeDrag);
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("keyup", onKeyUp);
      window.removeEventListener("blur", onBlur);
    };
  }, []);

  useEffect(
    () =>
      subscribeDesktopFileDrops(target, (payload) => {
        const shiftHeld = payload.shiftKey || shiftPressedRef.current;
        setNativeDragging(false);
        setNativeShift(false);
        cbRef.current(payload, shiftHeld);
      }),
    [target],
  );

  return {
    setDropTargetEl,
    nativeDragging,
    nativeShift,
    clearNativeDrag: () => {
      setNativeDragging(false);
      setNativeShift(false);
    },
  };
}
