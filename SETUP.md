# Digital Center Data Search — v1.0.0 Foundation Setup

মূল ভিত্তি (foundation) থেকে নতুন করে শুরু: সংস্করণ এখন **v1.0.0** (desktop + Android)।

## যা আছে
- **Google Login**: OAuth 2.0 + PKCE। Desktop-এ loopback redirect (`http://127.0.0.1:8765/auth/callback`), Android-এ deep link (`dcds://auth`)। টোকেন শুধু নিজের ডিভাইসে থাকে।
- **Google Drive Sync**: Drive-এর PDF/CSV/JSON/TXT ডাউনলোড হয়ে `data/male|female|general`-এ স্থায়ী অফলাইন থাকে; একই ফাইল আবার ডাউনলোড হয় না; তারপর অফলাইনে সার্চ।
- **Licensing**: ECDSA (P-256) সই করা লাইসেন্স কী, ১৪ দিনের ট্রায়াল, মেয়াদ/প্ল্যান যাচাই অফলাইনে। Private key অ্যাপে নেই — শুধু admin-এর কাছে।
- **OCR**: স্ক্যান PDF/ছবির queue; desktop-এ Tesseract (বাংলা+ইংরেজি) দিয়ে এখনই চলে (OCR.md)। Android-এ on-device OCR পরের ধাপ।
- আগের সব: male/female/general, নাম/পিতা-মাতা/জন্মতারিখ/দলিল নম্বর সার্চ, বাংলা-ইংরেজি সংখ্যা মিল, আংশিক/হুবহু/fuzzy, লাইব্রেরি/স্ট্যাটাস/টেস্ট ট্যাব, emerald glass UI, থিম/কাস্টমাইজ, GitHub Releases অটো-আপডেট।

## Google Cloud সেটআপ (একবার, মালিকের অ্যাকাউন্টে)
1. https://console.cloud.google.com → নতুন প্রজেক্ট (যেমন `Digital Center Data Search`)।
2. APIs & Services → Library → **Google Drive API** Enable করুন।
3. OAuth consent screen: External, অ্যাপের নাম ও ইমেইল দিন; scope যোগ করুন `drive.readonly`, `openid`, `email`, `profile`। টেস্ট চলাকালে নিজের Gmail-কে Test user যোগ করুন।
4. Credentials → Create OAuth client ID:
   - **Desktop app** → Client ID + Secret পাবেন। Desktop অ্যাপের `/account` পেজে বসান।
   - **Android / installed** ব্যবহারের জন্য Client ID Android অ্যাপে প্রথম Login-এ বসান; redirect `dcds://auth`। (Google-এর নিয়ম অনুযায়ী client type অনুযায়ী redirect মিলিয়ে নিন; না মিললে consent screen-এর Test user ও client type যাচাই করুন।)
5. Client ID/Secret কখনো GitHub-এ বা অন্যের কাছে পাঠাবেন না। Desktop-এ এগুলো শুধু লোকাল `config.json`-এ থাকে।

## লাইসেন্স বিক্রি (admin)
```sh
# private key: admin/license-private.pem — গোপন রাখুন, ব্যাকআপ নিন, অ্যাপ/GitHub-এ কখনো নয়
GO111MODULE=off go run tools/licensegen/main.go -key admin/license-private.pem -email buyer@example.com -plan pro -days 365
```
বের হওয়া কী ক্রেতাকে দিন; ক্রেতা অ্যাপে "লাইসেন্স সক্রিয় করুন"-এ বসালেই হবে (অফলাইন যাচাই)।

## আপডেট
GitHub Releases (`musakazimroni/digital-center-data-search`) থেকে অটো-আপডেট। v1.0.0 থেকে শুরু বলে আগের v3.0.0 release সরিয়ে **v1.0.0** release-এ নতুন APK/EXE attach করতে হবে, নাহলে অ্যাপ v3-কে "নতুন আপডেট" দেখাবে। Android-এ versionCode 1 বলে পুরনো v3 ইনস্টল থাকলে আগে uninstall করে v1 বসাতে হবে (ডেটা আবার যোগ করতে হবে)।
