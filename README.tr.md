<div align="center">

# 🐹 Gopher Bazaar

**Web güvenliğini öğrenmek, sızma testi pratiği yapmak ve güvenlik araçlarını / yapay zekâ ajanlarını kıyaslamak için Go ile yazılmış, bilerek zafiyetli bırakılmış bir e-ticaret uygulaması.**

[English](README.md) · [Görevler](docs/CHALLENGES.md) · [Çözümler](solutions/README.md) · [Katkı](CONTRIBUTING.md)

</div>

> [!CAUTION]
> **Bu uygulama kasıtlı olarak güvensizdir.** NoSQL enjeksiyonu, komut enjeksiyonu, SSRF ve daha fazlasını içerir.
> **Yalnızca kendi bilgisayarınızda veya izole bir laboratuvar ağında** çalıştırın. Asla herkese açık bir sunucuya, paylaşılan bir ağa veya gerçek kimlik bilgileri olan bir bulut hesabına kurmayın.
> Docker varsayılan olarak yalnızca `127.0.0.1` adresine bağlanır. Öyle kalsın.

## Neden Gopher Bazaar?

Bilinen zafiyetli uygulamaların çoğu PHP, Node.js veya Java ile yazılmıştır. Go bugün backend ve bulut araçlarının her yerinde, ama pratik yapılabilecek gerçekçi ve modern Go hedefleri az. Gopher Bazaar bu boşluğu doldurur:

- **Modern, idiomatik Go:** standart kütüphane `net/http` yönlendirmesi, `html/template`, MongoDB driver v2. Hatalar, gerçek Go geliştiricilerinin yaptığı hatalara benzer.
- **20 kataloglanmış zafiyet:** her biri **OWASP Top 10 (2021)** ve **CWE** ile eşlenmiş, kolay / orta / zor olarak derecelendirilmiş.
- 7 görev için **bayrak** (`BAZAAR{...}`) ve bir bonus bayrak; ilerleme ölçülebilir.
- **İpuçları ve tam çözümler**, her hatanın nasıl *düzeltileceği* dahil. Hem saldırı hem güvenli kodlama eğitimi için uygun.
- **Otomatik exploit doğrulaması** (`scripts/verify.sh`) CI'da çalışır; zafiyetler korunur, sonuçlar tekrarlanabilir. Bu sayede **DAST/SAST araçları ve yapay zekâ güvenlik ajanları için kıyas (benchmark) hedefi** olarak kullanılabilir.
- **Tek komutla çalışır**; bulut hesabı veya dış servis gerekmez.

## Hızlı başlangıç

```bash
git clone https://github.com/meliketepeli/gopher-bazaar.git
cd gopher-bazaar
docker compose up -d --build
# http://127.0.0.1:8080 adresini açın
```

Her şeyi sıfırlamak için:

```bash
docker compose down -v && docker compose up -d --build
```

Docker olmadan (Go 1.25+ ve yerel MongoDB 7+ gerekir):

```bash
MONGO_URI=mongodb://localhost:27017 RESET_DB=true go run ./cmd/server
```

Yapılandırma değişkenleri ve proje yapısı için [İngilizce README](README.md#configuration)'ye bakın.

## Görevler

20 görevin tamamı, ipuçlarıyla birlikte **[docs/CHALLENGES.md](docs/CHALLENGES.md)** dosyasında. Çözümler ve düzeltmeler **[solutions/README.md](solutions/README.md)** içinde (spoiler!). Uygulama içinde: `/challenges`.

Hazır hesaplar: `alice / alice123`, `bob / bob123`. `admin` şifresini bulmak size kalmış.

## Kıyas (benchmark) olarak kullanım

```bash
docker compose down -v && docker compose up -d --build
./scripts/verify.sh http://127.0.0.1:8080
```

## Katkı

Yeni görevler, kasıtsız hataların düzeltmeleri, çeviriler ve çözüm yazıları memnuniyetle karşılanır. Önce **[CONTRIBUTING.md](CONTRIBUTING.md)** dosyasını okuyun.

## Yasal uyarı

Yalnızca eğitim ve yetkili testler içindir. Burada öğrendiğiniz teknikleri sahibi olmadığınız veya yazılı izniniz olmayan sistemlere karşı kullanmayın. [MIT Lisansı](LICENSE) ile yayınlanmıştır.
