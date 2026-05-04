// ---------- DTOs (mirror internal/api/dto.go) ----------

export interface ProjectDTO {
  index: number;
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

// ---------- HTTP helpers ----------

const BASE = "";

async function request<T>(path: string): Promise<T> {
  const res = await fetch(BASE + path);
  if (!res.ok) {
    const body = (await res
      .json()
      .catch(() => ({ error: res.statusText }))) as { error?: string };
    throw new Error(body.error ?? res.statusText);
  }
  return res.json() as Promise<T>;
}

// ---------- API functions ----------

export function getProjects(): Promise<ProjectDTO[]> {
  return request<ProjectDTO[]>("/api/v1/projects");
}

export function getTags(projectIndex: number): Promise<TagDTO[]> {
  return request<TagDTO[]>(`/api/v1/projects/${projectIndex}/tags`);
}

export function getPatterns(projectIndex: number): Promise<PatternDTO[]> {
  return request<PatternDTO[]>(`/api/v1/projects/${projectIndex}/patterns`);
}

export function auditSingle(
  projectIndex: number,
  tag: string,
): Promise<AuditResultDTO> {
  return request<AuditResultDTO>(
    `/api/v1/projects/${projectIndex}/audit/single?tag=${encodeURIComponent(tag)}`,
  );
}

export function auditCompare(
  projectIndex: number,
  from: string,
  to: string,
): Promise<AuditResultDTO> {
  return request<AuditResultDTO>(
    `/api/v1/projects/${projectIndex}/audit/compare?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
  );
}

export function auditPattern(
  projectIndex: number,
  pattern: string,
): Promise<AuditResultDTO> {
  return request<AuditResultDTO>(
    `/api/v1/projects/${projectIndex}/audit/pattern?pattern=${encodeURIComponent(pattern)}`,
  );
}
