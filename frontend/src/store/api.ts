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
  }),
})

export const {
  useResolveIdentityQuery,
  useVerifyHandleQuery,
  useGetDIDDocumentQuery,
  useLazyResolveIdentityQuery,
  useLazyVerifyHandleQuery,
  useLazyGetDIDDocumentQuery,
} = atprotoApi
