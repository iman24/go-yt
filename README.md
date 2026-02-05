# go-yt

YouTube audio player CLI yang dibuat dengan Go dan Bubble Tea UI framework.

## Fitur

- 🔍 Pencarian video YouTube
- 🎵 Putar audio dengan MPV
- 📋 Queue management
- 🎨 TUI yang cantik dengan Bubble Tea
- ⚙️ Konfigurasi via environment variables

## Prasyarat

- Go 1.21 atau lebih baru
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) - untuk mendapatkan URL audio
- [mpv](https://mpv.io/) - untuk memutar audio

### Instalasi Prasyarat

**Ubuntu/Debian:**
```bash
sudo apt install mpv yt-dlp
```

**macOS:**
```bash
brew install mpv yt-dlp
```

**Arch Linux:**
```bash
sudo pacman -S mpv yt-dlp
```

## Instalasi

1. Clone repository:
```bash
git clone <repository-url>
cd go-yt
```

2. Copy file `.env.example` menjadi `.env`:
```bash
cp .env.example .env
```

3. Edit `.env` dan masukkan YouTube API Key Anda:
```bash
YOUTUBE_API_KEY=your-api-key-here
```

> **Cara mendapatkan YouTube API Key:**
> 1. Buka [Google Cloud Console](https://console.cloud.google.com/)
> 2. Buat project baru atau pilih project yang ada
> 3. Enable YouTube Data API v3
> 4. Buat credentials (API Key)
> 5. Copy API key ke file `.env`

4. Build aplikasi:
```bash
go build -o go-yt ./cmd/go-yt
```

## Penggunaan

Jalankan aplikasi:
```bash
./go-yt
```

### Keyboard Shortcuts

**Layar Pencarian:**
- `Enter` - Cari video
- `q` atau `Ctrl+C` - Keluar

**Layar Hasil:**
- `Enter` atau `p` - Putar video yang dipilih
- `a` - Tambah ke antrean
- `n` - Putar video selanjutnya dari antrean
- `b` - Kembali ke pencarian
- `q` atau `Ctrl+C` - Keluar
- `↑/↓` - Navigasi hasil

**Input Antrean:**
- Masukkan nomor: `1,2,3-5` (single, comma-separated, atau range)
- `Enter` - Tambah ke antrean
- `n` - Putar antrean
- `Esc` - Batal

## Konfigurasi

Semua konfigurasi dilakukan via environment variables di file `.env`:

| Variable | Deskripsi | Default | Required |
|----------|-----------|---------|----------|
| `YOUTUBE_API_KEY` | YouTube Data API v3 key | - | ✅ |
| `YOUTUBE_MAX_RESULTS` | Jumlah hasil pencarian | 10 | ❌ |

## Struktur Proyek

```
go-yt/
├── cmd/
│   └── go-yt/          # Main application entry point
│       └── main.go
├── internal/           # Private application code
│   ├── config/         # Configuration management
│   ├── youtube/        # YouTube API client
│   ├── player/         # MPV player integration
│   └── ui/             # Bubble Tea UI components
├── .env.example        # Example environment configuration
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Development

Build untuk development:
```bash
go build -o go-yt ./cmd/go-yt
```

Run tanpa build:
```bash
go run ./cmd/go-yt
```

## Lisensi

MIT

## Credits

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) - YouTube downloader
- [mpv](https://mpv.io/) - Media player

---

**Note:** Proyek ini dikembangkan dengan bantuan AI assistant **Antigravity** oleh Google DeepMind untuk refactoring dan implementasi best practices Go.
