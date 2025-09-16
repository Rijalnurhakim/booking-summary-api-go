# Build script untuk Booking Summary API
Write-Host "🚀 Building Booking Summary API..." -ForegroundColor Green

# Bersihkan build sebelumnya
if (Test-Path "build") {
    Remove-Item -Path "build/*" -Recurse -Force
    Write-Host "🧹 Cleaned previous builds" -ForegroundColor Yellow
}

# Buat folder build jika belum ada
if (!(Test-Path "build")) {
    New-Item -Path "build" -ItemType Directory | Out-Null
}

# Build aplikasi
Write-Host "🔨 Building application..." -ForegroundColor Cyan
go build -o "build/booking-summary-api.exe" cmd/api/main.go

# Cek jika build berhasil
if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Build successful!" -ForegroundColor Green
    Write-Host "📦 Output: build/booking-summary-api.exe" -ForegroundColor Green
    Write-Host "💡 Run: .\build\booking-summary-api.exe" -ForegroundColor Yellow
} else {
    Write-Host "❌ Build failed!" -ForegroundColor Red
    exit 1
}