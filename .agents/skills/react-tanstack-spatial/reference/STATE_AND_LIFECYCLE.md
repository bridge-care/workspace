# Standarisasi State Management dan Siklus Hidup Komponen

Dokumen ini mendefinisikan konfigurasi TanStack Query v5, Zustand store terisolasi, dan integrasi Leaflet pada React 19.

## Konfigurasi TanStack Query Client

```typescript
import { QueryClient } from '@tanstack/react-query';

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 5,
      gcTime: 1000 * 60 * 30,
      retry: 2,
      refetchOnWindowFocus: false,
    },
  },
});
```

Konfigurasi di atas mengatur durasi penyimpanan cache selama lima menit dan retensi garbage collection selama tiga puluh menit tanpa refetch otomatis saat fokus jendela browser berganti.

## Zustand Session Store

```typescript
import { create } from 'zustand';

interface AuthSessionState {
  isAuthenticated: boolean;
  userId: string | null;
  setSession: (userId: string) => void;
  clearSession: () => void;
}

export const useAuthSessionStore = create<AuthSessionState>((set) => ({
  isAuthenticated: false,
  userId: null,
  setSession: (userId: string) => set({ isAuthenticated: true, userId }),
  clearSession: () => set({ isAuthenticated: false, userId: null }),
}));
```

Store di atas mengelola status autentikasi lokal tanpa menyimpan data entitas bisnis yang bersumber dari API server.

## Verifikasi Linter Frontend

Pemeriksaan kualitas kode frontend dijalankan melalui perintah:

```bash
npm run lint
```

Perintah di atas mengevaluasi kepatuhan sintaksis TypeScript Strict Mode dan aturan ESLint v9 Flat Config.
