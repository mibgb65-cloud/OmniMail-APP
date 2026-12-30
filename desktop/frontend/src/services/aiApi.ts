import type {
  AskMailRequest,
  ComposeAssistRequest,
  AiMailInsight as BackendInsight,
  AiChatTurn as BackendChatTurn,
  ChatMemory,
  MailSummaryOptions,
  MailDraftOptions,
  ModelsRequest,
  SaveConfigRequest,
  TestResult,
} from "../../bindings/omnimail/internal/ai/models";
import * as AiService from "../../bindings/omnimail/services/aiservice";
import { t } from "../i18n";
import {
  AGENT_EVENT_MODELS_UPDATED,
  emitAgentEvent,
} from "../state/agentEventDispatch";
import { isWailsDesktop } from "../state/storageHelpers";
import type { AppSettings } from "../types/settings";
import type { AiChatTurn, AiMailInsight } from "../types/workspace";
import { mapBackendSettings } from "./profileApi";

export type {
  ChatMemory,
  AskMailRequest,
  ComposeAssistRequest,
  ModelsRequest,
  SaveConfigRequest,
  TestResult,
};

function requireDesktop() {
  if (!isWailsDesktop()) throw new Error(t("ai.desktopOnlyAiError"));
}

function mapTurn(turn: BackendChatTurn): AiChatTurn {
  return { ...turn, role: turn.role === "assistant" ? "assistant" : "user" };
}

function mapInsight(ins: BackendInsight): AiMailInsight {
  return {
    summaryTitle: ins.summaryTitle ?? "",
    summary: ins.summary ?? "",
    deadlines: ins.deadlines ?? [],
    draftTag: ins.draftTag ?? "",
    draftReply: ins.draftReply ?? "",
    sourceLanguage: ins.sourceLanguage,
    summaryLanguage: ins.summaryLanguage,
    draftLanguage: ins.draftLanguage,
    draftTargetLanguage: ins.draftTargetLanguage,
    draftTone: ins.draftTone,
    cached: ins.cached,
  };
}

export const aiApi = {
  async saveProviderConfig(req: SaveConfigRequest): Promise<AppSettings> {
    requireDesktop();
    const saved = await AiService.SaveAiProviderConfig(req);
    emitAgentEvent(AGENT_EVENT_MODELS_UPDATED, undefined);
    return mapBackendSettings(saved as unknown as Partial<AppSettings>);
  },

  async getApiKeyMask(provider: string, baseUrl: string): Promise<string> {
    return isWailsDesktop() ? AiService.GetAiApiKeyMask(provider, baseUrl) : "";
  },

  async clearApiKey(provider: string, baseUrl: string): Promise<AppSettings> {
    requireDesktop();
    const saved = await AiService.ClearAiApiKey(provider, baseUrl);
    emitAgentEvent(AGENT_EVENT_MODELS_UPDATED, undefined);
    return mapBackendSettings(saved as unknown as Partial<AppSettings>);
  },

  async fetchModels(req: ModelsRequest): Promise<string[]> {
    requireDesktop();
    const models = await AiService.FetchAiModels(req);
    emitAgentEvent(AGENT_EVENT_MODELS_UPDATED, undefined);
    return models ?? [];
  },

  async testConnection(req: SaveConfigRequest): Promise<TestResult> {
    requireDesktop();
    return AiService.TestAiConnection(req);
  },

  testTranslationConnection() {
    requireDesktop();
    return AiService.TestTranslationConnection();
  },

  async getCachedInsight(
    mailId: string,
    override = false,
  ): Promise<{
    insight: AiMailInsight | null;
    turns: AiChatTurn[];
    archived: number;
  }> {
    if (!isWailsDesktop() || !mailId)
      return { insight: null, turns: [], archived: 0 };
    const dto = await AiService.GetCachedMailInsight(mailId, override);
    const ins = dto.insight ? mapInsight(dto.insight) : null;
    return {
      insight: ins,
      turns: (dto.turns ?? []).map(mapTurn),
      archived: dto.archived,
    };
  },

  async readChatArchive(mailId: string, before: number, override: boolean) {
    const page = await AiService.ReadChatArchive(mailId, before, override);
    return { turns: (page.turns ?? []).map(mapTurn), before: page.before };
  },

  async previewChatMemory(
    mailId: string,
    question: string,
    override: boolean,
  ): Promise<ChatMemory> {
    if (!isWailsDesktop())
      return { total: 0, recent: [], related: [], highlights: [] };
    return AiService.PreviewChatMemory(mailId, question, override);
  },

  async clearMailChat(mailId: string) {
    if (isWailsDesktop()) await AiService.ClearMailChat(mailId);
  },

  summarizeMail(
    mailId: string,
    consentConfirmed: boolean,
    forceRefresh: boolean,
    options: MailSummaryOptions,
  ) {
    return AiService.SummarizeMail(
      mailId,
      consentConfirmed,
      forceRefresh,
      options,
    ).then(mapInsight);
  },

  generateReplyDraft(
    mailId: string,
    consentConfirmed: boolean,
    options: MailDraftOptions,
  ) {
    return AiService.GenerateReplyDraft(mailId, consentConfirmed, options).then(
      mapInsight,
    );
  },

  async askMailStream(req: {
    requestId: string;
    mailId: string;
    question: string;
    analysisOnly?: boolean;
    consentConfirmed: boolean;
    allowSensitiveOverride?: boolean;
  }): Promise<string> {
    return AiService.AskMailStream(req);
  },

  async assistComposeStream(req: {
    draftId?: string;
    action: string;
    tone: string;
    subject?: string;
    body: string;
    prompt?: string;
    consentConfirmed: boolean;
  }): Promise<string> {
    return AiService.AssistComposeStream({
      draftId: req.draftId ?? "",
      action: req.action,
      tone: req.tone,
      subject: req.subject ?? "",
      body: req.body,
      prompt: req.prompt ?? "",
      consentConfirmed: req.consentConfirmed,
    });
  },

  async cancelRequest(requestId: string): Promise<void> {
    if (!isWailsDesktop() || !requestId) return;
    await AiService.CancelAiRequest(requestId);
  },
};
