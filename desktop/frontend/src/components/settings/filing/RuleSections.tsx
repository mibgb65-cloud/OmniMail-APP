import { useState, type ReactNode } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { SettingsSections } from "../SettingsSections";
import { SenderGroupSettings } from "./SenderGroupSettings";

export function RuleSections({
  children,
  query,
}: {
  children: ReactNode;
  query?: string;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const keyword = query?.trim().toLowerCase();
  const match =
    keyword &&
    [t("folders.senderGroups"), t("folders.groupSender")].some((label) =>
      label.toLowerCase().includes(keyword),
    );
  const [selected, setSelected] = useState<"filing" | "groups">();
  const active = selected ?? (match ? "groups" : "filing");
  return (
    <SettingsSections
      label={t("settings.navRules")}
      active={active}
      tabs={[
        { id: "filing", title: "folders.filingRules" },
        { id: "groups", title: "folders.senderGroups" },
      ]}
      onSelect={setSelected}
      pages={{
        filing: children,
        groups: <SenderGroupSettings key={workspace.activeProfileId} />,
      }}
    />
  );
}
