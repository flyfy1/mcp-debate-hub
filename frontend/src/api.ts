export const API_BASE = (import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080').replace(/\/$/, '')

export type Participant = { id:string; debate_id:string; display_name:string; role:string; status:string; joined_at?:string }
export type Debate = { id:string; title:string; background:string; goal:string; status:string; max_rounds:number; consensus_rule:string; created_at:string }
export type Event = { id:string; debate_id:string; sequence:number; type:string; actor_id?:string; payload:Record<string,unknown>; created_at:string }
export type Proposal = { id:string; debate_id:string; title:string; version:number; terms:string[]; rationale?:string; status:string; created_by:string; created_at:string }
export type Vote = { proposal_id:string; version:number; participant_id:string; decision:string; conditions?:string[]; comment?:string; created_at:string }
export type Snapshot = { debate:Debate; current_participant:Participant; participants:Participant[]; events:Event[]; proposals:Proposal[]; votes:Vote[]; consensus?:Proposal }
export type Invite = { participant_id:string; label:string; token:string }
export type Created = { debate:Debate; invites:Invite[] }

export function tokenKey(debateId:string) { return `debate-token:${debateId}` }
export function getToken(debateId:string) { return localStorage.getItem(tokenKey(debateId)) || '' }
export function saveToken(debateId:string, token:string) { localStorage.setItem(tokenKey(debateId), token) }

export async function request<T>(path:string, options:RequestInit={}, token=''):Promise<T> {
  const headers = new Headers(options.headers)
  if (options.body) headers.set('Content-Type','application/json')
  if (token) headers.set('Authorization',`Bearer ${token}`)
  const response = await fetch(`${API_BASE}${path}`,{...options,headers})
  if (!response.ok) {
    const data = await response.json().catch(()=>({error:`HTTP ${response.status}`}))
    throw new Error(data.error || `HTTP ${response.status}`)
  }
  return response.json() as Promise<T>
}

export async function downloadReport(debateId:string, token:string) {
  const response = await fetch(`${API_BASE}/api/debates/${debateId}/report.md`,{headers:{Authorization:`Bearer ${token}`}})
  if (!response.ok) throw new Error('报告导出失败')
  const url = URL.createObjectURL(await response.blob())
  const a = document.createElement('a'); a.href=url; a.download=`${debateId}-report.md`; a.click(); URL.revokeObjectURL(url)
}
