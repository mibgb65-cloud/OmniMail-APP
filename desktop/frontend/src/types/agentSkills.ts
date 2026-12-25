export interface AgentSkillMeta {
  disabled?: boolean;
  id: string;
  slash: string;
  title: string;
  description: string;
  prompt: string;
  custom?: boolean;
}

export interface AgentKnowledgeScan {
  dir: string;
  name: string;
  docCount: number;
  mdCount: number;
  pdfCount: number;
  txtCount: number;
  csvCount: number;
  skills: AgentSkillMeta[];
}
