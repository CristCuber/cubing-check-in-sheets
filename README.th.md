# WCA Competitor List

[English](README.md) | ภาษาไทย

สร้างใบเช็คอินผู้เข้าแข่งขัน (PDF) สำหรับพิมพ์ใช้ในงานแข่งของ [World Cube Association](https://www.worldcubeassociation.org/)

**เปิดใช้ได้ที่: https://cristcuber.github.io/wca-competitor-list/**

ไม่ต้องติดตั้งอะไร หน้าเว็บทำงานในเบราว์เซอร์ของคุณ โดยอ่านรายชื่อจากเว็บ WCA แล้วสร้าง PDF ในเครื่องของคุณเอง

## วิธีใช้

1. ใส่ competition ID (ส่วนท้ายของ URL หน้างานบนเว็บ WCA) หรือวางลิงก์ทั้งอัน
2. กด **Load competition**
3. ถ้ามีรายชื่อ First-timer ที่ชื่อไม่ถูกต้อง ให้แก้บนเว็บ WCA แล้วโหลดใหม่อีกครั้ง
4. ดูตัวอย่าง แล้วดาวน์โหลดทีละไฟล์ หรือทั้งสองไฟล์เป็น zip

## ไฟล์ที่ได้

| ไฟล์ | รายชื่อในไฟล์ |
|---|---|
| `<competition ID>-check-in-first-timer.pdf` | ผู้แข่งขันที่ยังไม่มี WCA ID |
| `<competition ID>-check-in-returner.pdf` | ผู้แข่งขันที่มี WCA ID แล้ว |

- มีเฉพาะผู้ที่การลงทะเบียนได้รับการอนุมัติแล้ว (accepted)
- เรียงตามตัวอักษรและแบ่งกลุ่มตามอักษรตัวแรก พิมพ์เฉพาะชื่อภาษาอังกฤษ
- มีคอลัมน์ ID, WCA ID, Name, Gender, Country, Sign และ Remark โดยเว้นช่อง **Sign** และ **Remark** ว่างไว้ให้เขียนด้วยมือ

### การตรวจชื่อ First-timer

First-timer ที่ชื่อมีปัญหาตามตารางนี้จะ**ไม่อยู่ใน PDF** จนกว่าจะแก้ชื่อ

| ปัญหา | ตัวอย่างชื่อที่ถูกต้อง |
|---|---|
| ไม่เว้นวรรคก่อนชื่อภาษาท้องถิ่น | `Somchai Jaidee (สมชาย ใจดี)` |
| ไม่มีนามสกุล | `Somchai Jaidee` |
| เว้นวรรคซ้อนกันสองช่อง | `Somchai Jaidee` |
| ไม่มีชื่อภาษาอังกฤษ | `Somchai Jaidee (สมชาย ใจดี)` |
| มีคำที่ไม่ได้ขึ้นต้นด้วยตัวพิมพ์ใหญ่ | `Somchai Jaidee` |

ชื่อของผู้ที่เคยแข่งแล้วจะไม่ถูกตรวจ

## รันในเครื่องตัวเอง

ต้องมี [Go](https://go.dev/dl/) 1.19 ขึ้นไป

```bash
go run ./cmd
```

คำสั่งนี้เปิดหน้าเว็บแบบเดียวกันในเครื่องที่ http://127.0.0.1:8080 หรือใช้พอร์ตอื่นที่ว่างถ้าพอร์ตนี้ถูกใช้อยู่ กด Ctrl+C เพื่อหยุด

| ตัวเลือก | ผลลัพธ์ |
|---|---|
| `-addr 127.0.0.1:9000` | ใช้ที่อยู่อื่น |
| `-no-browser` | ไม่เปิดเบราว์เซอร์ให้ |
| `-cli` | ถาม competition ID ใน terminal แล้วบันทึก PDF ไว้ข้างตัวโปรแกรม |

ถ้าจะใช้ `-cli` ให้ build โปรแกรมก่อน เพราะ `go run` วางโปรแกรมไว้ในโฟลเดอร์ชั่วคราว ไฟล์ PDF จึงไปอยู่ที่นั่นด้วย

```bash
go build -o dist/wca-competitor-list ./cmd
```

```bash
./dist/wca-competitor-list -cli
```

## สำหรับนักพัฒนา

| โฟลเดอร์ | เนื้อหา |
|---|---|
| `generater/` | อ่านข้อมูลจาก WCA ตรวจชื่อ สร้าง PDF และไฟล์ zip |
| `web/` | หน้าเว็บในเครื่อง รวมถึงสไตล์และธีมที่ใช้ร่วมกับ GitHub Pages |
| `site/` | หน้าเว็บ GitHub Pages และสคริปต์ build |
| `cmd/` | โปรแกรมสำหรับรันในเครื่อง ส่วน `cmd/wasm/` คือเวอร์ชันเบราว์เซอร์ (WebAssembly) |

หน้าเว็บมีสองชุด คือ `web/index.html` (ในเครื่อง) และ `site/index.html` กับ `site/app.js` (GitHub Pages) ถ้าแก้ต้องแก้ทั้งสองชุดให้ตรงกัน

รันเทสต์:

```bash
go test ./...
```

Build หน้า GitHub Pages คำสั่งนี้จะแทนที่ทุกอย่างใน `dist/`:

```bash
site/build.sh
```

เปิดดูที่ http://localhost:8090:

```bash
python3 -m http.server 8090 --directory dist
```

เมื่อ push เข้า `main` ระบบจะรันเทสต์และเผยแพร่หน้าเว็บให้อัตโนมัติ ([workflow](.github/workflows/pages.yml))
