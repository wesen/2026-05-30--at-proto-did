import { configureStore } from '@reduxjs/toolkit'
import { atprotoApi } from './api'

export const store = configureStore({
  reducer: {
    [atprotoApi.reducerPath]: atprotoApi.reducer,
  },
  middleware: (getDefaultMiddleware) =>
    getDefaultMiddleware().concat(atprotoApi.middleware),
})

export type RootState = ReturnType<typeof store.getState>
export type AppDispatch = typeof store.dispatch
