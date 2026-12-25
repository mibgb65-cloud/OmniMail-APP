import { useLayoutEffect, useRef } from "react";

function tabStops(dialog: HTMLElement) {
  const items = dialog.querySelectorAll<HTMLElement>(
    'button, input, textarea, select, a[href], [tabindex], [contenteditable="true"]',
  );
  return [...items].filter(
    (node) =>
      node.tabIndex >= 0 &&
      !node.matches(':disabled, input[type="hidden"]') &&
      !node.closest('[inert], [hidden], [aria-hidden="true"]') &&
      node.checkVisibility?.({ visibilityProperty: true }) !== false,
  );
}

export function useSettingsFocus() {
  const ref = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    const previous = document.activeElement;
    if (!dialog.contains(previous)) {
      tabStops(dialog)[0]?.focus({ preventScroll: true });
    }
    const onTab = (event: KeyboardEvent) => {
      if (event.key !== "Tab" || event.defaultPrevented) return;
      const active = document.activeElement;
      // 独立弹出的选择器和子弹窗自行管理键盘。
      if (active !== document.body && !dialog.contains(active)) return;
      const stops = tabStops(dialog);
      const first = stops[0];
      const last = stops[stops.length - 1];
      if (
        active === document.body ||
        active === (event.shiftKey ? first : last)
      ) {
        event.preventDefault();
        (event.shiftKey ? last : first)?.focus();
      }
    };
    document.addEventListener("keydown", onTab);
    return () => {
      document.removeEventListener("keydown", onTab);
      if (
        document.activeElement !== document.body &&
        !dialog.contains(document.activeElement)
      )
        return;
      // 打开设置后菜单及窄窗抽屉会卸载，返回常驻的空间入口。
      const target =
        previous instanceof HTMLElement &&
        previous !== document.body &&
        previous.isConnected &&
        !dialog.contains(previous)
          ? previous
          : document.querySelector<HTMLElement>(
              ".sidebar-frame .space-trigger",
            );
      target?.focus({ preventScroll: true });
    };
  }, []);
  return ref;
}
