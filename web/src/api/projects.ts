import { triggerNativeDownload } from "@/lib/native-download";

import { http } from "./http";
import type {
  ApiDocNode,
  BugActivity,
  BugAttachment,
  BugComment,
  BugStatusTransitionInput,
  BurndownChart,
  DevDocNode,
  IssueActivity,
  IssueAttachment,
  IssueComment,
  KanbanBoard,
  PageResult,
  ProductProject,
  ProjectBug,
  ProjectBugCreateInput,
  ProjectBugUpdateInput,
  ProjectIteration,
  ProjectIssue,
  ProjectMember,
  ProjectRole,
  Requirement,
  RequirementAttachment,
  RequirementComment,
  RequirementStatusOption,
  UserOption,
} from "./types";

export type ListQuery = Record<string, string | number | boolean | undefined | null>;

function toQuery(params?: ListQuery): Record<string, string | number | boolean> {
  const out: Record<string, string | number | boolean> = {};
  if (!params) return out;
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === "") continue;
    out[k] = v;
  }
  return out;
}

export async function listProjects(params?: ListQuery): Promise<PageResult<ProductProject>> {
  const { body } = await http.get<PageResult<ProductProject>>("/projects", {
    query: toQuery(params),
  });
  return body;
}

export async function getProject(id: number): Promise<ProductProject> {
  const { body } = await http.get<ProductProject>(`/projects/${id}`);
  return body;
}

export async function createProject(input: Record<string, unknown>): Promise<ProductProject> {
  const { body } = await http.post<ProductProject>("/projects", input);
  return body;
}

export async function updateProject(
  id: number,
  input: Record<string, unknown>,
): Promise<ProductProject> {
  const { body } = await http.put<ProductProject>(`/projects/${id}`, input);
  return body;
}

export async function archiveProject(id: number): Promise<ProductProject> {
  const { body } = await http.post<ProductProject>(`/projects/${id}/archive`, {});
  return body;
}

export async function deleteProject(id: number): Promise<void> {
  await http.delete(`/projects/${id}`);
}

export async function listRequirementStatuses(): Promise<RequirementStatusOption[]> {
  const { body } = await http.get<{ items: RequirementStatusOption[] }>(
    "/projects/meta/requirement-statuses",
  );
  return body.items;
}

export async function listUserOptions(keyword?: string): Promise<UserOption[]> {
  const { body } = await http.get<{ items: UserOption[] }>("/projects/meta/user-options", {
    query: keyword ? { keyword } : undefined,
  });
  return body.items ?? [];
}

export async function listMembers(projectID: number): Promise<ProjectMember[]> {
  const { body } = await http.get<{ items: ProjectMember[] }>(`/projects/${projectID}/members`);
  return body.items ?? [];
}

export async function addProjectMember(
  projectID: number,
  userID: number,
  role: Exclude<ProjectRole, "owner">,
): Promise<ProjectMember> {
  const { body } = await http.post<ProjectMember>(`/projects/${projectID}/members`, {
    user_id: userID,
    role,
  });
  return body;
}

export async function updateProjectMember(
  projectID: number,
  userID: number,
  role: Exclude<ProjectRole, "owner">,
): Promise<ProjectMember> {
  const { body } = await http.put<ProjectMember>(`/projects/${projectID}/members/${userID}`, {
    role,
  });
  return body;
}

export async function removeProjectMember(projectID: number, userID: number): Promise<void> {
  await http.delete(`/projects/${projectID}/members/${userID}`);
}

export async function transferProjectOwner(
  projectID: number,
  userID: number,
): Promise<ProductProject> {
  const { body } = await http.post<ProductProject>(
    `/projects/${projectID}/members/transfer-owner`,
    {
      user_id: userID,
    },
  );
  return body;
}

export async function listRequirements(
  projectID: number,
  query?: Record<string, string | number | boolean | undefined>,
): Promise<PageResult<Requirement>> {
  const q = Object.fromEntries(
    Object.entries(query ?? {}).filter(([, v]) => v !== undefined && v !== ""),
  ) as Record<string, string | number | boolean>;
  const { body } = await http.get<PageResult<Requirement>>(`/projects/${projectID}/requirements`, {
    query: q,
  });
  return body;
}

export async function getRequirement(projectID: number, id: number): Promise<Requirement> {
  const { body } = await http.get<Requirement>(`/projects/${projectID}/requirements/${id}`);
  return body;
}

export async function createRequirement(
  projectID: number,
  input: Record<string, unknown>,
): Promise<Requirement> {
  const { body } = await http.post<Requirement>(`/projects/${projectID}/requirements`, input);
  return body;
}

export async function updateRequirement(
  projectID: number,
  id: number,
  input: Record<string, unknown>,
): Promise<Requirement> {
  const { body } = await http.put<Requirement>(`/projects/${projectID}/requirements/${id}`, input);
  return body;
}

export async function deleteRequirement(projectID: number, id: number): Promise<void> {
  await http.delete(`/projects/${projectID}/requirements/${id}`);
}

export async function listRequirementComments(
  projectID: number,
  requirementID: number,
): Promise<RequirementComment[]> {
  const { body } = await http.get<{ items: RequirementComment[] }>(
    `/projects/${projectID}/requirements/${requirementID}/comments`,
  );
  return body.items;
}

export async function createRequirementComment(
  projectID: number,
  requirementID: number,
  content: string,
): Promise<RequirementComment> {
  const { body } = await http.post<RequirementComment>(
    `/projects/${projectID}/requirements/${requirementID}/comments`,
    { content },
  );
  return body;
}

export async function updateRequirementComment(
  projectID: number,
  requirementID: number,
  commentID: number,
  content: string,
): Promise<RequirementComment> {
  const { body } = await http.put<RequirementComment>(
    `/projects/${projectID}/requirements/${requirementID}/comments/${commentID}`,
    { content },
  );
  return body;
}

export async function deleteRequirementComment(
  projectID: number,
  requirementID: number,
  commentID: number,
): Promise<void> {
  await http.delete(`/projects/${projectID}/requirements/${requirementID}/comments/${commentID}`);
}

export async function listRequirementAttachments(
  projectID: number,
  requirementID: number,
): Promise<RequirementAttachment[]> {
  const { body } = await http.get<{ items: RequirementAttachment[] }>(
    `/projects/${projectID}/requirements/${requirementID}/attachments`,
  );
  return body.items;
}

export async function uploadRequirementAttachment(
  projectID: number,
  requirementID: number,
  file: File,
): Promise<RequirementAttachment> {
  const form = new FormData();
  form.append("file", file);
  const { body } = await http.post<RequirementAttachment>(
    `/projects/${projectID}/requirements/${requirementID}/attachments`,
    form,
  );
  return body;
}

export async function deleteRequirementAttachment(
  projectID: number,
  requirementID: number,
  attachmentID: number,
): Promise<void> {
  await http.delete(
    `/projects/${projectID}/requirements/${requirementID}/attachments/${attachmentID}`,
  );
}

export async function downloadRequirementAttachment(
  projectID: number,
  requirementID: number,
  attachmentID: number,
): Promise<void> {
  await triggerNativeDownload(
    `/api/v1/projects/${projectID}/requirements/${requirementID}/attachments/${attachmentID}/download`,
  );
}

export async function listBugsAcrossProjects(params?: ListQuery): Promise<PageResult<ProjectBug>> {
  const { body } = await http.get<PageResult<ProjectBug>>("/projects/bugs", {
    query: toQuery(params),
  });
  return body;
}

export async function listProjectBugs(
  projectID: number,
  params?: ListQuery,
): Promise<PageResult<ProjectBug>> {
  const { body } = await http.get<PageResult<ProjectBug>>(`/projects/${projectID}/bugs`, {
    query: toQuery(params),
  });
  return body;
}

export async function getProjectBug(projectID: number, bugID: number): Promise<ProjectBug> {
  const { body } = await http.get<ProjectBug>(`/projects/${projectID}/bugs/${bugID}`);
  return body;
}

export async function createProjectBug(
  projectID: number,
  input: ProjectBugCreateInput | Record<string, unknown>,
): Promise<ProjectBug> {
  const { body } = await http.post<ProjectBug>(`/projects/${projectID}/bugs`, input);
  return body;
}

export async function updateProjectBug(
  projectID: number,
  bugID: number,
  input: ProjectBugUpdateInput | Record<string, unknown>,
): Promise<ProjectBug> {
  const { body } = await http.put<ProjectBug>(`/projects/${projectID}/bugs/${bugID}`, input);
  return body;
}

export async function deleteProjectBug(projectID: number, bugID: number): Promise<void> {
  await http.delete(`/projects/${projectID}/bugs/${bugID}`);
}

export async function transitionProjectBugStatus(
  projectID: number,
  bugID: number,
  input: BugStatusTransitionInput | { status: string; comment?: string },
): Promise<ProjectBug> {
  const { body } = await http.put<ProjectBug>(`/projects/${projectID}/bugs/${bugID}/status`, input);
  return body;
}

export async function listProjectBugActivities(
  projectID: number,
  bugID: number,
): Promise<BugActivity[]> {
  const { body } = await http.get<{ items?: BugActivity[] } | BugActivity[]>(
    `/projects/${projectID}/bugs/${bugID}/activities`,
  );
  return Array.isArray(body) ? body : (body.items ?? []);
}

export async function listProjectBugComments(
  projectID: number,
  bugID: number,
): Promise<BugComment[]> {
  const { body } = await http.get<{ items?: BugComment[] } | BugComment[]>(
    `/projects/${projectID}/bugs/${bugID}/comments`,
  );
  return Array.isArray(body) ? body : (body.items ?? []);
}

export async function createProjectBugComment(
  projectID: number,
  bugID: number,
  content: string,
): Promise<BugComment> {
  const { body } = await http.post<BugComment>(`/projects/${projectID}/bugs/${bugID}/comments`, {
    content,
  });
  return body;
}

export async function updateProjectBugComment(
  projectID: number,
  bugID: number,
  commentID: number,
  content: string,
): Promise<BugComment> {
  const { body } = await http.put<BugComment>(
    `/projects/${projectID}/bugs/${bugID}/comments/${commentID}`,
    { content },
  );
  return body;
}

export async function deleteProjectBugComment(
  projectID: number,
  bugID: number,
  commentID: number,
): Promise<void> {
  await http.delete(`/projects/${projectID}/bugs/${bugID}/comments/${commentID}`);
}

export async function uploadProjectBugCommentAttachment(
  projectID: number,
  bugID: number,
  commentID: number,
  file: File,
): Promise<BugAttachment> {
  const form = new FormData();
  form.append("file", file);
  const { body } = await http.post<BugAttachment>(
    `/projects/${projectID}/bugs/${bugID}/comments/${commentID}/attachments`,
    form,
  );
  return body;
}

export async function listProjectBugAttachments(
  projectID: number,
  bugID: number,
): Promise<BugAttachment[]> {
  const { body } = await http.get<{ items?: BugAttachment[] } | BugAttachment[]>(
    `/projects/${projectID}/bugs/${bugID}/attachments`,
  );
  return Array.isArray(body) ? body : (body.items ?? []);
}

export async function uploadProjectBugAttachment(
  projectID: number,
  bugID: number,
  file: File,
): Promise<BugAttachment> {
  const form = new FormData();
  form.append("file", file);
  const { body } = await http.post<BugAttachment>(
    `/projects/${projectID}/bugs/${bugID}/attachments`,
    form,
  );
  return body;
}

export async function deleteProjectBugAttachment(
  projectID: number,
  bugID: number,
  attachmentID: number,
): Promise<void> {
  await http.delete(`/projects/${projectID}/bugs/${bugID}/attachments/${attachmentID}`);
}

export async function downloadProjectBugAttachment(
  projectID: number,
  bugID: number,
  attachmentID: number,
): Promise<void> {
  await triggerNativeDownload(
    `/api/v1/projects/${projectID}/bugs/${bugID}/attachments/${attachmentID}/download`,
  );
}

export async function listDocTree(projectID: number): Promise<ApiDocNode[]> {
  const { body } = await http.get<{ items: ApiDocNode[] }>(`/projects/${projectID}/docs`);
  return body.items;
}

export async function getDocNode(projectID: number, nodeID: number): Promise<ApiDocNode> {
  const { body } = await http.get<ApiDocNode>(`/projects/${projectID}/docs/${nodeID}`);
  return body;
}

export async function createDocNode(
  projectID: number,
  input: Record<string, unknown>,
): Promise<ApiDocNode> {
  const { body } = await http.post<ApiDocNode>(`/projects/${projectID}/docs`, input);
  return body;
}

export async function updateDocNode(
  projectID: number,
  nodeID: number,
  input: Record<string, unknown>,
): Promise<ApiDocNode> {
  const { body } = await http.put<ApiDocNode>(`/projects/${projectID}/docs/${nodeID}`, input);
  return body;
}

export async function moveDocNode(
  projectID: number,
  nodeID: number,
  input: { parent_id?: number | null; sort_order?: number },
): Promise<ApiDocNode> {
  const { body } = await http.post<ApiDocNode>(`/projects/${projectID}/docs/${nodeID}/move`, input);
  return body;
}

export async function deleteDocNode(projectID: number, nodeID: number): Promise<void> {
  await http.delete(`/projects/${projectID}/docs/${nodeID}`);
}

async function uploadDocFile(
  endpoint: string,
  parentID: number | null,
  file: File,
): Promise<{ items?: ApiDocNode[] } | ApiDocNode> {
  const form = new FormData();
  form.append("file", file);
  if (parentID !== null) form.append("parent_id", String(parentID));
  const { body } = await http.post<{ items?: ApiDocNode[] } | ApiDocNode>(endpoint, form);
  return body;
}

export async function uploadMarkdown(
  projectID: number,
  parentID: number | null,
  file: File,
): Promise<ApiDocNode> {
  return (await uploadDocFile(`/projects/${projectID}/docs/upload`, parentID, file)) as ApiDocNode;
}

export async function importDocsZIP(
  projectID: number,
  parentID: number | null,
  file: File,
): Promise<ApiDocNode[]> {
  const body = await uploadDocFile(`/projects/${projectID}/docs/import-zip`, parentID, file);
  return "items" in body ? (body.items ?? []) : [];
}

export async function exportDocsZIP(projectID: number): Promise<void> {
  await triggerNativeDownload(`/api/v1/projects/${projectID}/docs/export-zip`);
}

export async function listDevDocTree(projectID: number): Promise<DevDocNode[]> {
  const { body } = await http.get<{ items: DevDocNode[] }>(`/projects/${projectID}/dev-docs`);
  return body.items;
}

export async function getDevDocNode(projectID: number, nodeID: number): Promise<DevDocNode> {
  const { body } = await http.get<DevDocNode>(`/projects/${projectID}/dev-docs/${nodeID}`);
  return body;
}

export async function createDevDocNode(
  projectID: number,
  input: Record<string, unknown>,
): Promise<DevDocNode> {
  const { body } = await http.post<DevDocNode>(`/projects/${projectID}/dev-docs`, input);
  return body;
}

export async function updateDevDocNode(
  projectID: number,
  nodeID: number,
  input: Record<string, unknown>,
): Promise<DevDocNode> {
  const { body } = await http.put<DevDocNode>(`/projects/${projectID}/dev-docs/${nodeID}`, input);
  return body;
}

export async function moveDevDocNode(
  projectID: number,
  nodeID: number,
  input: { parent_id?: number | null; sort_order?: number },
): Promise<DevDocNode> {
  const { body } = await http.post<DevDocNode>(
    `/projects/${projectID}/dev-docs/${nodeID}/move`,
    input,
  );
  return body;
}

export async function deleteDevDocNode(projectID: number, nodeID: number): Promise<void> {
  await http.delete(`/projects/${projectID}/dev-docs/${nodeID}`);
}

export async function uploadDevMarkdown(
  projectID: number,
  parentID: number | null,
  file: File,
): Promise<DevDocNode> {
  return (await uploadDocFile(
    `/projects/${projectID}/dev-docs/upload`,
    parentID,
    file,
  )) as DevDocNode;
}

export async function importDevDocsZIP(
  projectID: number,
  parentID: number | null,
  file: File,
): Promise<DevDocNode[]> {
  const body = await uploadDocFile(`/projects/${projectID}/dev-docs/import-zip`, parentID, file);
  return "items" in body ? ((body.items ?? []) as DevDocNode[]) : [];
}

export async function exportDevDocsZIP(projectID: number): Promise<void> {
  await triggerNativeDownload(`/api/v1/projects/${projectID}/dev-docs/export-zip`);
}

// ---------------------------------------------------------------------------
// Unified work items (requirements/bugs/tasks) — /issues endpoints
// ---------------------------------------------------------------------------

export type IssueCreateInput = {
  type: "requirement" | "bug" | "task";
  title: string;
  description?: string;
  status?: string;
  severity?: string;
  priority?: string;
  assignee_id?: number | null;
  repository_id?: number | null;
  branch?: string;
  tags?: string;
  iteration_id?: number | null;
};

export type IssueUpdateInput = Partial<Omit<IssueCreateInput, "type">>;

export async function listIssuesAcrossProjects(
  params?: ListQuery,
): Promise<PageResult<ProjectIssue>> {
  const { body } = await http.get<PageResult<ProjectIssue>>("/projects/issues", {
    query: toQuery(params),
  });
  return body;
}

export async function listProjectIssues(
  projectID: number,
  params?: ListQuery,
): Promise<PageResult<ProjectIssue>> {
  const { body } = await http.get<PageResult<ProjectIssue>>(`/projects/${projectID}/issues`, {
    query: toQuery(params),
  });
  return body;
}

export async function getProjectIssue(projectID: number, issueID: number): Promise<ProjectIssue> {
  const { body } = await http.get<ProjectIssue>(`/projects/${projectID}/issues/${issueID}`);
  return body;
}

/** Resolves one work item without knowing its project (notification deep links). */
export async function getIssueById(issueID: number): Promise<ProjectIssue> {
  const { body } = await http.get<ProjectIssue>(`/projects/issues/${issueID}`);
  return body;
}

export async function createProjectIssue(
  projectID: number,
  input: IssueCreateInput,
): Promise<ProjectIssue> {
  const { body } = await http.post<ProjectIssue>(`/projects/${projectID}/issues`, input);
  return body;
}

export async function updateProjectIssue(
  projectID: number,
  issueID: number,
  input: IssueUpdateInput,
): Promise<ProjectIssue> {
  const { body } = await http.put<ProjectIssue>(`/projects/${projectID}/issues/${issueID}`, input);
  return body;
}

export async function deleteProjectIssue(projectID: number, issueID: number): Promise<void> {
  await http.delete(`/projects/${projectID}/issues/${issueID}`);
}

export async function transitionProjectIssueStatus(
  projectID: number,
  issueID: number,
  input: { status: string; comment?: string },
): Promise<ProjectIssue> {
  const { body } = await http.put<ProjectIssue>(
    `/projects/${projectID}/issues/${issueID}/status`,
    input,
  );
  return body;
}

export async function listProjectIssueActivities(
  projectID: number,
  issueID: number,
): Promise<IssueActivity[]> {
  const { body } = await http.get<{ items?: IssueActivity[] } | IssueActivity[]>(
    `/projects/${projectID}/issues/${issueID}/activities`,
  );
  return Array.isArray(body) ? body : (body.items ?? []);
}

export async function listProjectIssueComments(
  projectID: number,
  issueID: number,
): Promise<IssueComment[]> {
  const { body } = await http.get<{ items?: IssueComment[] } | IssueComment[]>(
    `/projects/${projectID}/issues/${issueID}/comments`,
  );
  return Array.isArray(body) ? body : (body.items ?? []);
}

export async function createProjectIssueComment(
  projectID: number,
  issueID: number,
  content: string,
  mentionUserIds?: number[],
): Promise<IssueComment> {
  const { body } = await http.post<IssueComment>(
    `/projects/${projectID}/issues/${issueID}/comments`,
    { content, mention_user_ids: mentionUserIds ?? [] },
  );
  return body;
}

export async function updateProjectIssueComment(
  projectID: number,
  issueID: number,
  commentID: number,
  content: string,
): Promise<IssueComment> {
  const { body } = await http.put<IssueComment>(
    `/projects/${projectID}/issues/${issueID}/comments/${commentID}`,
    { content },
  );
  return body;
}

export async function deleteProjectIssueComment(
  projectID: number,
  issueID: number,
  commentID: number,
): Promise<void> {
  await http.delete(`/projects/${projectID}/issues/${issueID}/comments/${commentID}`);
}

export async function listProjectIssueAttachments(
  projectID: number,
  issueID: number,
): Promise<IssueAttachment[]> {
  const { body } = await http.get<{ items?: IssueAttachment[] } | IssueAttachment[]>(
    `/projects/${projectID}/issues/${issueID}/attachments`,
  );
  return Array.isArray(body) ? body : (body.items ?? []);
}

export async function uploadProjectIssueAttachment(
  projectID: number,
  issueID: number,
  file: File,
): Promise<IssueAttachment> {
  const form = new FormData();
  form.append("file", file);
  const { body } = await http.post<IssueAttachment>(
    `/projects/${projectID}/issues/${issueID}/attachments`,
    form,
  );
  return body;
}

export async function uploadProjectIssueCommentAttachment(
  projectID: number,
  issueID: number,
  commentID: number,
  file: File,
): Promise<IssueAttachment> {
  const form = new FormData();
  form.append("file", file);
  const { body } = await http.post<IssueAttachment>(
    `/projects/${projectID}/issues/${issueID}/comments/${commentID}/attachments`,
    form,
  );
  return body;
}

export async function deleteProjectIssueAttachment(
  projectID: number,
  issueID: number,
  attachmentID: number,
): Promise<void> {
  await http.delete(`/projects/${projectID}/issues/${issueID}/attachments/${attachmentID}`);
}

export async function downloadProjectIssueAttachment(
  projectID: number,
  issueID: number,
  attachmentID: number,
): Promise<void> {
  await triggerNativeDownload(
    `/api/v1/projects/${projectID}/issues/${issueID}/attachments/${attachmentID}/download`,
  );
}

export async function watchProjectIssue(projectID: number, issueID: number): Promise<void> {
  await http.post(`/projects/${projectID}/issues/${issueID}/watchers`, {});
}

export async function unwatchProjectIssue(projectID: number, issueID: number): Promise<void> {
  await http.delete(`/projects/${projectID}/issues/${issueID}/watchers`);
}

export async function isWatchingProjectIssue(projectID: number, issueID: number): Promise<boolean> {
  const { body } = await http.get<{ watching: boolean }>(
    `/projects/${projectID}/issues/${issueID}/watchers`,
  );
  return body.watching;
}

// ---------------------------------------------------------------------------
// Kanban
// ---------------------------------------------------------------------------

export async function getProjectKanban(params: {
  projectID: number;
  type: "requirement" | "bug" | "task";
  includeTerminal?: boolean;
  iterationId?: number | null;
  keyword?: string;
}): Promise<KanbanBoard> {
  const { projectID, ...query } = params;
  const { body } = await http.get<KanbanBoard>(`/projects/${projectID}/issues/kanban`, {
    query: toQuery({
      type: query.type,
      include_terminal: query.includeTerminal ?? false,
      iteration_id: query.iterationId ?? undefined,
      keyword: query.keyword || undefined,
    }),
  });
  return body;
}

export async function getCrossProjectKanban(params: {
  type: "requirement" | "bug" | "task";
  projectID?: number;
  includeTerminal?: boolean;
  keyword?: string;
}): Promise<KanbanBoard> {
  const { body } = await http.get<KanbanBoard>("/projects/issues/kanban", {
    query: toQuery({
      type: params.type,
      project_id: params.projectID,
      include_terminal: params.includeTerminal ?? false,
      keyword: params.keyword || undefined,
    }),
  });
  return body;
}

export async function listIssueStatuses(
  issueType: "requirement" | "bug" | "task",
): Promise<RequirementStatusOption[]> {
  const { body } = await http.get<{ items: RequirementStatusOption[] }>(
    "/projects/meta/issue-statuses",
    { query: { type: issueType } },
  );
  return body.items;
}

// ---------------------------------------------------------------------------
// Iterations
// ---------------------------------------------------------------------------

export type IterationInput = {
  name?: string;
  goal?: string;
  start_date?: string;
  end_date?: string;
  status?: "planned" | "active" | "closed";
};

export async function listProjectIterations(projectID: number): Promise<ProjectIteration[]> {
  const { body } = await http.get<{ items: ProjectIteration[] }>(
    `/projects/${projectID}/iterations`,
  );
  return body.items ?? [];
}

export async function createProjectIteration(
  projectID: number,
  input: IterationInput,
): Promise<ProjectIteration> {
  const { body } = await http.post<ProjectIteration>(`/projects/${projectID}/iterations`, input);
  return body;
}

export async function updateProjectIteration(
  projectID: number,
  iterationID: number,
  input: IterationInput,
): Promise<ProjectIteration> {
  const { body } = await http.put<ProjectIteration>(
    `/projects/${projectID}/iterations/${iterationID}`,
    input,
  );
  return body;
}

export async function deleteProjectIteration(
  projectID: number,
  iterationID: number,
): Promise<void> {
  await http.delete(`/projects/${projectID}/iterations/${iterationID}`);
}

export async function getIterationBurndown(
  projectID: number,
  iterationID: number,
): Promise<BurndownChart> {
  const { body } = await http.get<BurndownChart>(
    `/projects/${projectID}/iterations/${iterationID}/burndown`,
  );
  return body;
}
