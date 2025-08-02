===========================
🧠 BFF (Backend For Frontend)
GoLang + gRPC + .NET
===========================

Bu proje, web ve mobil istemciler için özelleştirilmiş veri sunan bir BFF (Backend For Frontend) mimarisidir. 
Backend GoLang ile yazılmıştır ve üç adet .NET tabanlı GRPC servisle haberleşir.

---------------------------
📦 Mimaride Neler Var?
---------------------------

- GoLang ile yazılmış Fiber tabanlı REST API
- .NET GRPC servisleri:
    - UserService
    - CourseService
    - UserXCourseService
- grpc.NewClient ile modern GRPC client bağlantısı
- Katmanlı yapı: handler → service → repository

---------------------------
🌐 API Uç Noktaları
---------------------------

GET /                   → Karşılama mesajı
GET /getall             → Web için tüm veriler (userName, title, description)
GET /mobile/getall      → Mobil için sadeleştirilmiş veri (userName, course title)

---------------------------
📁 Proje Yapısı (Go)
---------------------------

cmd/                   → Ana uygulama girişi
config/                → .env dosyasını yükler
logger/                → zap logger
grpcclient/            → grpc.NewClient wrapper
internal/
  └── pb/              → ProtoGo çıktıları
  └── repository/      → GRPC verisi çeken katman
  └── service/         → İş kuralları katmanı
handlers/              → Fiber endpoint handler'ları
proto/                 → Protobuf tanımları

---------------------------
🔧 Kurulum
---------------------------

1. Protobuf Derleme:
   protoc --go_out=. --go-grpc_out=. --proto_path=proto proto/*.proto

2. .NET GRPC servislerini çalıştır:
   dotnet run --project UserService
   dotnet run --project CourseService
   dotnet run --project UserXCourseService

3. Go BFF API'yi başlat:
   go run main.go

---------------------------
🧪 Örnek JSON
---------------------------

/getall (Web):
[
  {
    "userName": "Ali",
    "courseTitle": "GoLang 101",
    "description": "Temel GoLang eğitimi"
  }
]

/mobile/getall (Mobil):
[
  {
    "userName": "Ali",
    "courses": [
      { "id": "c1", "title": "GoLang 101" }
    ]
  }
]
