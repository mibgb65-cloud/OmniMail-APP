import aliyunExmailPng from "../../assets/providers/aliyun_exmail.png";
import feishuPng from "../../assets/providers/feishu.png";
import fastmailSvg from "../../assets/providers/fastmail.svg";
import gmailPng from "../../assets/providers/gmail.png";
import icloudPng from "../../assets/providers/icloud.png";
import linuxdoPng from "../../assets/providers/linuxdo.png";
import mail263Png from "../../assets/providers/mail263.png";
import museSvg from "../../assets/providers/muse.svg";
import naverPng from "../../assets/providers/naver.png";
import neteasePng from "../../assets/providers/netease.png";
import neteaseExmailPng from "../../assets/providers/netease_exmail.png";
import outlookPng from "../../assets/providers/outlook.png";
import qqPng from "../../assets/providers/qq.png";
import tencentExmailPng from "../../assets/providers/tencent_exmail.png";
import workbuddyPng from "../../assets/providers/workbuddy.png";
import yahooPng from "../../assets/providers/yahoo.png";
import yandexPng from "../../assets/providers/yandex.png";
import zohoExmailPng from "../../assets/providers/zoho_exmail.png";
import type { ProviderId } from "../../types/account";
import { Icon } from "./Icon";
import "./provider-icon.css";

export const OFFICIAL_ICONS: Partial<Record<ProviderId, string>> = {
  gmail: gmailPng,
  outlook: outlookPng,
  qq: qqPng,
  netease: neteasePng,
  icloud: icloudPng,
  yahoo: yahooPng,
  yandex: yandexPng,
  linuxdo: linuxdoPng,
  nevermail: naverPng,
  muse: museSvg,
  workbuddy: workbuddyPng,
  tencent_exmail: tencentExmailPng,
  aliyun_exmail: aliyunExmailPng,
  netease_exmail: neteaseExmailPng,
  feishu: feishuPng,
  mail263: mail263Png,
  zoho_exmail: zohoExmailPng,
  fastmail: fastmailSvg,
};

interface ProviderIconProps {
  provider: ProviderId;
  size?: number;
}

export function ProviderIcon({ provider, size = 24 }: ProviderIconProps) {
  const src = OFFICIAL_ICONS[provider];
  const fallbackIcon = provider === "local-archive" ? "archive" : "server";

  return (
    <span
      className="provider-icon"
      data-provider={provider}
      data-compact={size <= 20}
      style={{ width: size, height: size }}
    >
      {src ? (
        <img src={src} alt={provider} draggable={false} />
      ) : (
        <Icon name={fallbackIcon} size={size} />
      )}
    </span>
  );
}
