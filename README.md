# ระบบจัดการข้อมูลนักศึกษา (Student REST API)

ชื่อ: บุณยานุช นวลสุวรรณ์
รหัสนักศึกษา: 6609650103

โปรเจกต์นี้เป็นระบบ REST API สำหรับจัดการข้อมูลนักศึกษา  
พัฒนาด้วยภาษา Go ใช้ Gin Framework และฐานข้อมูล SQLite

---

## เครื่องมือที่ใช้
- Go
- Gin Framework
- SQLite (github.com/mattn/go-sqlite3)
- Thunder Client สำหรับทดสอบ API

---

## วิธีรันโปรเจกต์

1. เปิด Command Prompt (cmd)
2. เข้าไปยังโฟลเดอร์โปรเจกต์
3. เปิดใช้งาน CGO (จำเป็นสำหรับ SQLite)

```
set CGO_ENABLED=1
```

4. รันโปรแกรม

```
go run main.go
```

ถ้ารันสำเร็จ ระบบจะทำงานที่:
http://localhost:8080

---

## โครงสร้างโปรเจกต์

- handlers → จัดการ HTTP request และ response
- services → จัดการ logic ของระบบ
- repositories → ติดต่อกับฐานข้อมูล
- config → ตั้งค่าการเชื่อมต่อฐานข้อมูล
- students.db → ไฟล์ฐานข้อมูล SQLite

---

## API ที่รองรับ

### 1) ดูข้อมูลนักศึกษาทั้งหมด
GET /students

---

### 2) ดูข้อมูลนักศึกษาตาม id
GET /students/:id

---

### 3) เพิ่มนักศึกษาใหม่
POST /students

ตัวอย่างข้อมูลที่ส่งเข้าไป:

```json
{
  "id": "6609650103",
  "name": "Boonyanut",
  "major": "CS",
  "gpa": 3.75
}
```

---

### 4) แก้ไขข้อมูลนักศึกษา
PUT /students/:id

ตัวอย่าง:

```json
{
  "name": "Updated Name",
  "major": "IT",
  "gpa": 3.50
}
```

---

### 5) ลบนักศึกษา
DELETE /students/:id

ผลลัพธ์ที่ได้:
- 204 No Content

---

## การตรวจสอบความถูกต้องของข้อมูล (Validation)

- GPA ต้องอยู่ระหว่าง 0.00 - 4.00
- ถ้า GPA ไม่ถูกต้อง ระบบจะส่งกลับ:
  - 400 Bad Request
  - พร้อมข้อความแจ้ง error

ตัวอย่างกรณีผิด:

```json
{
  "name": "Test",
  "major": "IT",
  "gpa": 10
}
```

ผลลัพธ์:
400 Bad Request  
"gpa must be between 0.00 and 4.00"

---

## การทดสอบระบบ

ใช้ Thunder Client ใน VS Code ทดสอบ API ได้ เช่น

- GET http://localhost:8080/students
- POST http://localhost:8080/students
- PUT http://localhost:8080/students/{id}
- DELETE http://localhost:8080/students/{id}

---

โปรเจกต์นี้สามารถเพิ่ม แก้ไข ลบ และดูข้อมูลนักศึกษาได้ครบตามที่กำหนดใน Lab