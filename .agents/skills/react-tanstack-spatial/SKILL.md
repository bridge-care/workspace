---
name: react-tanstack-spatial
description: Panduan arsitektur antarmuka React 19, TypeScript strict mode, pemisahan TanStack Query v5 versus Zustand, siklus hidup peta Leaflet, dan koneksi dua tahap WebSocket.
---

# React TanStack Spatial Skill

Skill ini mengatur standarisasi implementasi Single Page Application React 19 pada direktori frontend.

## Pemisahan Kendali State

1. Dilarang menyimpan data respons API server ke dalam Zustand store. Seluruh data remote dikelola melalui TanStack Query v5.
2. Zustand store dibatasi hanya untuk sesi login lokal, status panggilan WebRTC aktif, dan interaksi kontrol modal.
3. Seluruh komponen ditulis menggunakan sintaks functional component dan TypeScript Strict Mode.

## Protokol Dua Tahap WebSocket

Frontend dilarang menghubungkan WebSocket secara langsung dengan menyematkan access token JWT pada query string. Alur koneksi wajib mengikuti format berikut:

```typescript
const requestTicket = async (consultationId: string): Promise<string> => {
  const res = await apiClient.post(`/api/v1/consultations/${consultationId}/ws-ticket`);
  return res.data.data.ticket;
};

const connectWebSocket = (ticket: string): WebSocket => {
  const wsUrl = `${import.meta.env.VITE_WS_URL}/consultations?ticket=${ticket}`;
  return new WebSocket(wsUrl);
};
```

Potongan kode di atas memisahkan otorisasi HTTP dengan koneksi real-time untuk mencegah kebocoran token pada log jaringan.

## Pengendalian Siklus Wadah Leaflet

Komponen Leaflet wajib membersihkan instans peta saat terjadi pergantian rute guna mencegah kebocoran memori:

```typescript
useEffect(() => {
  const mapInstance = L.map(containerRef.current).setView([latitude, longitude], 13);
  return () => {
    mapInstance.remove();
  };
}, [latitude, longitude]);
```

Blok kode di atas menghapus elemen DOM peta saat dependensi berubah atau komponen dilepas dari pohon render.

Dokumentasi detail query client dan integrasi Tailwind CSS tersedia pada berkas [STATE_AND_LIFECYCLE.md](./reference/STATE_AND_LIFECYCLE.md).
