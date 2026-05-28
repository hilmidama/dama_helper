export interface JiraConfig {
  jira_url: string
  email: string
  api_token: string
  project: string
  anthropic_key: string
}

export interface IssueStatus {
  name: string
  statusCategory: { colorName: string; name: string }
}

export interface IssueType {
  name: string
  iconUrl: string
}

export interface Priority {
  name: string
  iconUrl: string
}

export interface JiraUser {
  displayName: string
  emailAddress: string
  avatarUrls: { '48x48': string }
}

export interface IssueParent {
  id: string
  key: string
  fields: { summary: string; status: IssueStatus; issuetype: IssueType }
}

export interface IssueLinkType {
  id: string
  name: string
  inward: string
  outward: string
}

export interface IssueLink {
  id: string
  type: IssueLinkType
  inwardIssue?: JiraIssue
  outwardIssue?: JiraIssue
}

export interface IssueFields {
  summary: string
  status: IssueStatus
  issuetype: IssueType
  assignee: JiraUser | null
  priority: Priority | null
  parent?: IssueParent
  issuelinks: IssueLink[]
  description?: unknown   // Atlassian Document Format (ADF) JSON
}

export interface JiraIssue {
  id: string
  key: string
  fields: IssueFields
}

export interface SearchResult {
  issues: JiraIssue[]
  total: number
  maxResults: number
}

// Returned by /api/jira/my-tickets — already filtered to unlinked tickets
export interface UnlinkedResult {
  issues: JiraIssue[]
  total: number        // count after filtering
  total_found: number  // raw count from Jira before filtering
}

export interface LinkTypesResult {
  issueLinkTypes: IssueLinkType[]
}
