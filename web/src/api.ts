// ProjectInfoDTO matches backend for detailed project info
export interface ProjectInfoDTO {
  name: string;
  id: string;
  gitlabPath: string;
  gitlabUrl: string;
}
// Fetch detailed info for a single project
export function getProjectInfo(projectName: string): Promise<ProjectInfoDTO> {
  return request<ProjectInfoDTO>(`/api/v1/projects/${encodeURIComponent(projectName)}`);
}
// ---------- DTOs (mirror internal/api/dto.go) ----------

export interface ProjectDTO {
  name: string;
  id: string;
}

export interface TagDTO {
  name: string;
  shortId: string;
}

export interface PatternDTO {
  pattern: string;
}

export interface TicketDTO {
  key: string;
  title?: string;
  status: string;
  jiraUrl?: string;
}

export interface WarningDTO {
  shortId: string;
  title: string;
}

export interface AuditSummaryDTO {
  tagName: string;
  prevTagName: string;
  fromRef: string;
  toRef: string;
  pattern: string;
}

export interface AuditResultDTO {
  summary: AuditSummaryDTO;
  tickets: TicketDTO[];
  warnings: WarningDTO[];
}

export interface CommitDTO {
  shortId: string;
  title: string;
  tags: string[];
  gitLabUrl?: string;
}

export interface TicketSearchResultDTO {
  ticket: TicketDTO;
  commits: CommitDTO[];
}

// ---------- HTTP helpers ----------

const BASE = "";

async function request<T>(path: string): Promise<T> {
  const res = await fetch(BASE + path);
  const raw = await res.text();

  const parseJSON = <U>(text: string): U | null => {
    if (!text.trim()) return null;
    try {
      return JSON.parse(text) as U;
    } catch {
      return null;
    }
  };

  if (!res.ok) {
    const body = parseJSON<{ error?: string }>(raw);
    throw new Error(body.error ?? res.statusText);
  }

  const data = parseJSON<T>(raw);
  if (data !== null) {
    return data;
  }

  const preview = raw.slice(0, 120).replace(/\s+/g, " ").trim();
  throw new Error(
    `API returned non-JSON response for ${path}${preview ? `: ${preview}` : ""}`,
  );
}

// ---------- API functions ----------

export function getProjects(): Promise<ProjectDTO[]> {
  return request<ProjectDTO[]>("/api/v1/projects");
}

export function getTags(projectName: string): Promise<TagDTO[]> {
  return request<TagDTO[]>(
    `/api/v1/projects/${encodeURIComponent(projectName)}/tags`,
  );
}

export function getPatterns(projectName: string): Promise<PatternDTO[]> {
  return request<PatternDTO[]>(
    `/api/v1/projects/${encodeURIComponent(projectName)}/patterns`,
  );
}

export function auditSingle(
  projectName: string,
  tag: string,
): Promise<AuditResultDTO> {
  return request<AuditResultDTO>(
    `/api/v1/projects/${encodeURIComponent(projectName)}/audit/single?tag=${encodeURIComponent(tag)}`,
  );
}

export function auditCompare(
  projectName: string,
  from: string,
  to: string,
): Promise<AuditResultDTO> {
  return request<AuditResultDTO>(
    `/api/v1/projects/${encodeURIComponent(projectName)}/audit/compare?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
  );
}

export function auditPattern(
  projectName: string,
  pattern: string,
): Promise<AuditResultDTO> {
  return request<AuditResultDTO>(
    `/api/v1/projects/${encodeURIComponent(projectName)}/audit/pattern?pattern=${encodeURIComponent(pattern)}`,
  );
}

export function searchTicketByKey(
  projectName: string,
  ticketKey: string,
): Promise<TicketSearchResultDTO> {
  return request<TicketSearchResultDTO>(
    `/api/v1/projects/${encodeURIComponent(projectName)}/jira/tickets/${encodeURIComponent(ticketKey)}`,
  );
}
