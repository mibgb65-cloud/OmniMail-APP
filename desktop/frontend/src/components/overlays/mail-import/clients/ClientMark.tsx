import { useI18n } from "../../../../i18n";
import { Icon, type IconName } from "../../../common/Icon";
import { ProviderIcon } from "../../../common/ProviderIcon";

const symbols: Record<string, IconName> = {
  Thunderbird: "mailOpen",
  Foxmail: "mail",
  "Apple Mail": "mail",
  "Windows Live Mail": "inbox",
  Maildir: "folderOpen",
  Evolution: "atSymbol",
};
export function useClientLabel() {
  const { t } = useI18n();
  return (client: string) => {
    if (client === "NetEase MailMaster") return t("mailImport.mailMaster");
    if (client === "NetEase Flash Mail") return t("mailImport.flashMail");
    return client || t("mailImport.localFiles");
  };
}

export function ClientMark({ client }: { client: string }) {
  return (
    <span className="client-mark" data-client={client} aria-hidden="true">
      {client === "Outlook" ? (
        <ProviderIcon provider="outlook" size={21} />
      ) : client.startsWith("NetEase ") ? (
        <ProviderIcon provider="netease" size={21} />
      ) : (
        <Icon name={symbols[client] ?? "archive"} size={19} />
      )}
    </span>
  );
}
