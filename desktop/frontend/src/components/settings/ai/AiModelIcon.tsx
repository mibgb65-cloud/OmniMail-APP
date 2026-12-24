import ccswitch from "../../../assets/ai-models/ccswitch.png";
import claude from "../../../assets/ai-models/claude-color.png";
import deepseek from "../../../assets/ai-models/deepseek-color.png";
import doubao from "../../../assets/ai-models/doubao-color.png";
import gemini from "../../../assets/ai-models/gemini-color.png";
import xai from "../../../assets/ai-models/grok.png";
import kettu from "../../../assets/ai-models/kettu.png";
import kimi from "../../../assets/ai-models/kimi-color.png";
import lmstudio from "../../../assets/ai-models/lmstudio.png";
import magpie from "../../../assets/ai-models/magpie.png";
import mistral from "../../../assets/ai-models/mistral-color.png";
import ollama from "../../../assets/ai-models/ollama.png";
import openai from "../../../assets/ai-models/openai.png";
import openrouter from "../../../assets/ai-models/openrouter-color.png";
import qwen from "../../../assets/ai-models/qwen-color.png";
import siliconflow from "../../../assets/ai-models/siliconcloud-color.png";
import zhipu from "../../../assets/ai-models/zhipu-color.png";
import { Icon } from "../../common/Icon";

const logos: Record<string, string> = {
  ccswitch,
  claude,
  deepseek,
  doubao,
  gemini,
  xai,
  kettu,
  kimi,
  lmstudio,
  magpie,
  mistral,
  ollama,
  openai,
  openrouter,
  qwen,
  siliconflow,
  zhipu,
};
const families: [RegExp, string][] = [
  [/^(gpt|chatgpt|o[134])/, "openai"],
  [/^claude/, "claude"],
  [/^(gemini|gemma)/, "gemini"],
  [/^grok/, "xai"],
  [/^(mistral|mixtral|codestral)/, "mistral"],
  [/^deepseek/, "deepseek"],
  [/^qwen/, "qwen"],
  [/^(kimi|moonshot)/, "kimi"],
  [/^(glm|chatglm)/, "zhipu"],
  [/^doubao/, "doubao"],
];

export function AiModelIcon({
  provider,
  model,
  size = 18,
}: {
  provider: string;
  model?: string;
  size?: number;
}) {
  const name = model?.toLowerCase().split("/").at(-1);
  const family = name && families.find(([pattern]) => pattern.test(name))?.[1];
  const id = family || provider;
  if (!logos[id]) return <Icon name="server" size={size} />;
  return (
    <img
      className="ai-model-icon"
      data-brand={id}
      width={size}
      height={size}
      draggable={false}
      src={logos[id]}
      alt=""
    />
  );
}
