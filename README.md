# wtree

Aplikasi terminal kecil untuk membuat dan menghapus git worktree dari nomor issue.

Git worktree adalah folder kerja tambahan untuk repo yang sama. Tiap folder memakai branch yang berbeda, jadi beberapa task bisa dikerjakan tanpa bolak-balik pindah branch.

## Kebutuhan

- Go 1.27 atau lebih baru
- Git
- Remote repo bernama `origin`

`wtree` dibuat dan diuji di Windows.

## Pasang

Jalankan dari folder repo ini:

```powershell
go install .
```

Program terpasang di `%USERPROFILE%\go\bin`. Folder itu harus ada di PATH. Ulangi perintah ini setiap kali kodenya berubah.

## Cara pakai

`wtree` bekerja pada repo tempat perintahnya dijalankan. Subfolder dan worktree lain dari repo yang sama juga bisa.

### Membuat worktree

Branch harus sudah ada di GitHub.

```powershell
wtree create 62 63
```

Branch `feat/62-login` dibuatkan folder `feat-62-login` di sebelah folder utama:

```
projects\
  app\              folder utama
  feat-62-login\    worktree baru
```

Worktree yang sudah ada dilewati. Kalau satu nomor gagal, nomor berikutnya tetap diproses.

### Menghapus worktree

```powershell
wtree clean 62
```

Program menampilkan apa saja yang akan dihapus, lalu bertanya. Hanya jawaban `y` yang menghapus.

| Kondisi | Tindakan |
|---|---|
| Ada perubahan yang belum di-commit | Ditolak |
| Ada commit yang belum di-push | Ditolak |
| Branch tidak punya pasangan (upstream) di `origin` | Ditolak |
| Terminal sedang berada di dalam worktree itu | Ditolak |
| Ada file untracked | Ditampilkan, dihapus setelah `y` |
| Ada junction (link folder Windows) | Ditampilkan, link dilepas setelah `y`, isi folder asli tetap ada |

Branch dan container Docker tidak pernah disentuh.

> **Perhatian:** file yang di-ignore git, misalnya `.env` dan `vendor`, ikut terhapus tanpa ditampilkan satu per satu. Salin dulu kalau isinya masih dibutuhkan.

## Aturan mencocokkan nomor

Nomor issue adalah angka pertama di nama branch, dan harus sama persis.

| Branch | `62` | `13` |
|---|---|---|
| `feat/62-support-tls-13` | cocok | tidak |
| `feat/162-login` | tidak | tidak |

Kalau lebih dari satu branch cocok, program menampilkan daftarnya dan tidak memilih sendiri.

## Kalau ada masalah

**`branch tidak ditemukan di GitHub`**
Branch belum dibuat, atau sudah dihapus di GitHub, misalnya setelah merge. Kalau branch lokalnya masih ada dan ingin dibuka lagi, pakai git langsung:

```powershell
git worktree add ..\feat-62-login feat/62-login
```

**Isi worktree tertinggal dari GitHub**
`create` memakai branch lokal kalau sudah ada, dan tidak memperbaruinya. Jalankan `git pull` di dalam worktree itu.

**`clean` gagal dengan `Permission denied`**
Folder sedang dipakai terminal atau editor. Tutup dulu, lalu cek `git worktree list`. Kalau worktree-nya sudah tidak ada di daftar, hapus sisa foldernya secara manual.

## Batasan

- `create` belum memasang junction. Folder yang dibagikan lewat junction harus dipasang manual.
- `clean` memakai catatan git lokal untuk memeriksa commit yang belum di-push. Program tidak bertanya ke GitHub pada langkah ini.

## Pengembangan

```powershell
go test ./...
go vet ./...
golangci-lint run ./...
```

Test memakai repo git sementara, jadi tidak menyentuh repo asli.

Tiap paket punya satu tugas:

```
main.go              membaca perintah dan memeriksa nomor
internal\
  create\            perintah create
  clean\             perintah clean
    clean.go         alur utama
    untracked.go     mencari file untracked
    plan.go          menampilkan apa yang akan dihapus
    remove.go        menghapus
  safety\            menolak kalau ada kode yang belum aman di GitHub
  junction\          mencari junction
  issue\             mencocokkan nomor issue ke branch
  git\               menjalankan git dan membaca hasilnya
  prompt\            bertanya y/N
  folder\            membandingkan path folder
  testrepo\          membuat repo sementara, hanya untuk test
```

Paket `create` dan `clean` memakai paket lain, tidak pernah sebaliknya. Keduanya juga tidak saling memakai, kecuali test `clean` yang butuh worktree dari `create`.
