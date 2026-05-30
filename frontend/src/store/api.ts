import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react'

export interface ResolutionStep {
  step: string
  label: string
  query: string
  result: string
  status: 'success' | 'failed' | 'skipped'
  detail: string
  durationMs: number
}

export interface IdentityResult {
  input: string
  inputType: 'handle' | 'did'
  did: string
  handle: string
  steps: ResolutionStep[]
  didDocument: Record<string, unknown>
  signingKey: string
  pdsEndpoint: string
  verified: boolean
  errors: string[]
}

export interface VerificationResult {
  handle: string
  did: string
  handleToDid: string
  didToHandle: string
  handleMatch: boolean
  didMatch: boolean
  verified: boolean
  dnsResolution: string
  httpsResolution: string
}

export interface SigningKeyInfo {
  id: string
  type: string
  publicKeyMultibase: string
}

export interface PDSServiceInfo {
  id: string
  type: string
  serviceEndpoint: string
}

export interface DIDDocumentResult {
  did: string
  document: Record<string, unknown>
  handle: string
  signingKey: SigningKeyInfo | null
  pds: PDSServiceInfo | null
  handleVerified: boolean
}

export interface PermissionExplanation {
  scope: string
  resource: string
  resourceDescription: string
  parameters: Record<string, ParamDetail>
  summary: string
  riskLevel: string
  riskExplanation: string
}

export interface ParamDetail {
  value: string
  values?: string[]
  description: string
  isWildcard: boolean
}

export interface CollectionInfo {
  name: string
  count: number
  rev: string
}

export interface RepoDescription {
  did: string
  handle: string
  collections: CollectionInfo[]
  handleVerified: boolean
}

export interface RecordEntry {
  uri: string
  cid: string
  val: Record<string, unknown>
}

export interface RecordList {
  did: string
  collection: string
  records: RecordEntry[]
  cursor: string
}

export interface RecordResult {
  uri: string
  cid: string
  val: Record<string, unknown>
}

export interface Label {
  src: string
  uri: string
  val: string
  neg: boolean
  sig: string
  cts: string
}

export interface LabelResult {
  did: string
  labels: Label[]
}

export const atprotoApi = createApi({
  reducerPath: 'atprotoApi',
  baseQuery: fetchBaseQuery({ baseUrl: '/api' }),
  endpoints: (builder) => ({
    resolveIdentity: builder.query<IdentityResult, string>({
      query: (identifier) => `identity/resolve/${encodeURIComponent(identifier)}`,
    }),
    verifyHandle: builder.query<VerificationResult, string>({
      query: (handle) => `identity/verify/${encodeURIComponent(handle)}`,
    }),
    getDIDDocument: builder.query<DIDDocumentResult, string>({
      query: (did) => `identity/did-document/${encodeURIComponent(did)}`,
    }),
    describeRepo: builder.query<RepoDescription, string>({
      query: (did) => `repo/describe/${encodeURIComponent(did)}`,
    }),
    listRecords: builder.query<RecordList, { did: string; collection: string }>({
      query: ({ did, collection }) =>
        `repo/records/${encodeURIComponent(did)}/${collection}`,
    }),
    explainPermission: builder.query<PermissionExplanation, string>({
      query: (scope) => `permissions/explain/${encodeURIComponent(scope)}`,
    }),
    getRecord: builder.query<RecordResult, { did: string; collection: string; rkey: string }>({
      query: ({ did, collection, rkey }) =>
        `repo/record/${encodeURIComponent(did)}/${collection}/${rkey}`,
    }),
    getLabels: builder.query<LabelResult, string>({
      query: (did) => `labels/${encodeURIComponent(did)}`,
    }),
  }),
})

export const {
  useResolveIdentityQuery,
  useVerifyHandleQuery,
  useGetDIDDocumentQuery,
  useDescribeRepoQuery,
  useListRecordsQuery,
  useExplainPermissionQuery,
  useLazyResolveIdentityQuery,
  useLazyVerifyHandleQuery,
  useLazyGetDIDDocumentQuery,
  useLazyDescribeRepoQuery,
  useLazyListRecordsQuery,
  useLazyExplainPermissionQuery,
  useLazyGetRecordQuery,
  useLazyGetLabelsQuery,
} = atprotoApi
