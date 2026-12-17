# API Reference — CUCM 26

เวอร์ชัน `0.2.0-design` · สร้างจาก `openapi.yaml` (ถ้าขัดกัน ให้ยึด openapi.yaml) · รายละเอียดกฎธุรกิจอยู่ใน `BACKEND_HANDOFF.md`

## ภาพรวม

| หัวข้อ | รายละเอียด |
|---|---|
| Base URL | `/api` (หน้าเว็บเรียกผ่าน Vite proxy / reverse proxy) |
| Auth | cookie `camp_session` (HttpOnly) ได้จาก `POST /auth/line` — ไม่มี Bearer token |
| รูปแบบสำเร็จ | `{ "data": ..., "meta": { "serverTime": "2026-12-13T09:41:00+07:00" } }` |
| รูปแบบผิดพลาด | `{ "error": { "code": "SCORES_LOCKED", "message": "...", "requestId": "...", "details": {} } }` |
| เวลา | ทุกอย่างใช้เวลาเซิร์ฟเวอร์ หน้าเว็บคำนวณ offset จาก `meta.serverTime` |
| Backend | Go Fiber monolith ตัวเดียว |

**สิทธิ์ (role)** — แต่ละ endpoint ระบุ "ใครเรียกได้" backend ต้องตรวจทุกครั้ง
- `participant` = ลูกค่าย · `staff` = staff ทุกฝ่าย · `staff:GROUP` = พี่กลุ่ม · `staff:ACTIVITY` = พี่กิจกรรม · `admin` = Admin (ผ่านทุก endpoint)
- ระหว่าง "ดูในมุมมองของ role" (view-as) ทุก method ที่ไม่ใช่ GET ได้ `403 READ_ONLY_IMPERSONATION`

**Error codes**

| code | HTTP | ความหมาย |
|---|---|---|
| UNAUTHENTICATED | 401 | ไม่มี session |
| FORBIDDEN | 403 | role/ฝ่ายไม่มีสิทธิ์ |
| READ_ONLY_IMPERSONATION | 403 | กำลังดูในมุมมองคนอื่น แก้ไขไม่ได้ |
| CAMP_CLOSED | 403 | ปิดค่ายแล้ว (เฉพาะ participant/staff) |
| NOT_FOUND / CODE_NOT_FOUND | 404 | ไม่พบข้อมูล / ไม่พบรหัสประจำตัว |
| CODE_ALREADY_LINKED / ALREADY_LINKED | 409 | รหัสถูกผูกกับ LINE อื่นแล้ว / บัญชีนี้ผูกแล้ว |
| ACTIVITY_CLOSED / ACTIVITY_NOT_OPEN | 409 | กิจกรรมพิเศษปิดรับแล้ว / ยังไม่เปิด |
| ALREADY_SUBMITTED | 409 | กลุ่มส่งหลักฐานกิจกรรมนี้แล้ว |
| ALREADY_CHECKED_IN | 409 | เช็คชื่อรอบนี้แล้ว |
| ALREADY_REVERSED | 409 | รายการคะแนนถูกยกเลิกไปแล้ว |
| TOTAL_CHANGED | 409 | คะแนนรวมเปลี่ยนระหว่างปรับคะแนน ให้โหลดใหม่ |
| VALIDATION_FAILED | 422 | ข้อมูลไม่ถูกต้อง (ดู `details`) |
| NOTE_REQUIRED | 422 | สถานะนี้ต้องมีหมายเหตุ |
| SCORES_LOCKED | 423 | ล็อกคะแนนแล้ว |
| TOO_MANY_ATTEMPTS | 429 | ลองรหัสผิดเกินกำหนด (`details.retryAfterSeconds`) |

## สารบัญ

- [Auth & ผูกบัญชี](#auth) (5 endpoint)
- [ลูกค่าย](#participant) (8 endpoint)
- [Staff (พี่กลุ่ม / พี่กิจกรรม)](#staff) (7 endpoint)
- [พี่กิจกรรม — กิจกรรมพิเศษ](#activity-staff) (5 endpoint)
- [Admin](#admin) (59 endpoint)
- [Schemas](#schemas)

<a id="auth"></a>
## Auth & ผูกบัญชี

| Method | Path | ใครเรียกได้ | สรุป |
|---|---|---|---|
| `POST` | `/auth/line` | ทุกคน (ไม่ต้อง login) | แลก LINE ID token เป็น session cookie |
| `POST` | `/auth/logout` | ผู้ที่ login | ออกจากระบบ |
| `GET` | `/me` | ลูกค่าย, staff ทุกฝ่าย, Admin | ข้อมูลผู้ใช้ปัจจุบัน (ใช้ตัดสิน shell/แท็บ) |
| `POST` | `/link/preview` | ลูกค่าย | ตรวจรหัสประจำตัวก่อนผูก LINE (หน้า 0.2 → 0.3) |
| `POST` | `/link/confirm` | ลูกค่าย | ผูกบัญชี LINE กับข้อมูลลูกค่าย (หน้า 0.3) |

### `POST /auth/line`

**แลก LINE ID token เป็น session cookie**

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `idToken` | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: object |
| 401 | error (ดู Error codes) |

### `POST /auth/logout`

**ออกจากระบบ**

Responses

| HTTP | ผล |
|---|---|
| 204 | — |

### `GET /me`

**ข้อมูลผู้ใช้ปัจจุบัน (ใช้ตัดสิน shell/แท็บ)**

ใครเรียกได้: ลูกค่าย, staff ทุกฝ่าย, Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [Me](#schema-me) |

### `POST /link/preview`

**ตรวจรหัสประจำตัวก่อนผูก LINE (หน้า 0.2 → 0.3)**

ใครเรียกได้: ลูกค่าย

จำกัดการลองผิด (เช่น 5 ครั้ง/15 นาที ต่อบัญชีและ IP) ไม่คืนข้อมูลอ่อนไหว

Request

Content-Type: `application/json`

Body: [LinkRequest](#schema-linkrequest)

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [LinkPreview](#schema-linkpreview) |
| 404 | error (ดู Error codes) |
| 409 | error (ดู Error codes) |
| 429 | error (ดู Error codes) |

### `POST /link/confirm`

**ผูกบัญชี LINE กับข้อมูลลูกค่าย (หน้า 0.3)**

ใครเรียกได้: ลูกค่าย

Request

Content-Type: `application/json`

Body: [LinkRequest](#schema-linkrequest)

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [Me](#schema-me) |
| 409 | error (ดู Error codes) |
| 429 | error (ดู Error codes) |

<a id="participant"></a>
## ลูกค่าย

| Method | Path | ใครเรียกได้ | สรุป |
|---|---|---|---|
| `GET` | `/me/faculty-results` | ลูกค่าย | ผลคณะ 3 คณะของตัวเอง (การ์ดหน้าหลัก 1.1 / 1.1b) |
| `GET` | `/groups/me` | ลูกค่าย | กลุ่มของฉัน + พี่กลุ่ม (เบอร์สำหรับปุ่มฉุกเฉิน) + เพื่อน (ข้อมูลทั่วไป) |
| `GET` | `/groups/me/members/{userId}` | ลูกค่าย | ข้อมูลเพื่อนในกลุ่ม (1.5) — ไม่มีเบอร์ สุขภาพ หรือรหัส |
| `GET` | `/special-activities` | ลูกค่าย, staff ทุกฝ่าย, Admin | กิจกรรมพิเศษ — participant ได้เฉพาะ open/closed (ไม่มี draft) + สถานะการส่งของกลุ่มตัวเอง |
| `GET` | `/special-activities/{id}` | ลูกค่าย, staff ทุกฝ่าย, Admin |  |
| `POST` | `/special-activities/{id}/submissions` | ลูกค่าย | ส่งหลักฐานแทนกลุ่ม (1.3) — กลุ่มละ 1 ครั้ง, ตรวจ closesAt ที่ server |
| `GET` | `/scoreboard` | ลูกค่าย, staff ทุกฝ่าย, Admin | อันดับกลุ่ม — participant ได้ visible=false และ entries ว่างเมื่อ admin ซ่อน |
| `GET` | `/announcements` | ลูกค่าย, staff ทุกฝ่าย, Admin | ประกาศที่ audience ครอบคลุมผู้เรียก (ปักหมุดก่อน) |

### `GET /me/faculty-results`

**ผลคณะ 3 คณะของตัวเอง (การ์ดหน้าหลัก 1.1 / 1.1b)**

ใครเรียกได้: ลูกค่าย

ก่อนถึง faculty_reveal_at ต้องไม่มี results ใน response

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [MyFacultyResults](#schema-myfacultyresults) |

### `GET /groups/me`

**กลุ่มของฉัน + พี่กลุ่ม (เบอร์สำหรับปุ่มฉุกเฉิน) + เพื่อน (ข้อมูลทั่วไป)**

ใครเรียกได้: ลูกค่าย

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [MyGroup](#schema-mygroup) |

### `GET /groups/me/members/{userId}`

**ข้อมูลเพื่อนในกลุ่ม (1.5) — ไม่มีเบอร์ สุขภาพ หรือรหัส**

ใครเรียกได้: ลูกค่าย

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `userId` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [FriendProfile](#schema-friendprofile) |
| 404 | error (ดู Error codes) |

### `GET /special-activities`

**กิจกรรมพิเศษ — participant ได้เฉพาะ open/closed (ไม่มี draft) + สถานะการส่งของกลุ่มตัวเอง**

ใครเรียกได้: ลูกค่าย, staff ทุกฝ่าย, Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[SpecialActivity](#schema-specialactivity)> |

### `GET /special-activities/{id}`


ใครเรียกได้: ลูกค่าย, staff ทุกฝ่าย, Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [SpecialActivity](#schema-specialactivity) |
| 404 | error (ดู Error codes) |

### `POST /special-activities/{id}/submissions`

**ส่งหลักฐานแทนกลุ่ม (1.3) — กลุ่มละ 1 ครั้ง, ตรวจ closesAt ที่ server**

ใครเรียกได้: ลูกค่าย

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `multipart/form-data`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `text` | string |  | ยาวไม่เกิน 2000 |
| `images` | array<string (binary)> |  |  |

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [Submission](#schema-submission) |
| 409 | error (ดู Error codes) |
| 422 | error (ดู Error codes) |

### `GET /scoreboard`

**อันดับกลุ่ม — participant ได้ visible=false และ entries ว่างเมื่อ admin ซ่อน**

ใครเรียกได้: ลูกค่าย, staff ทุกฝ่าย, Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [Scoreboard](#schema-scoreboard) |

### `GET /announcements`

**ประกาศที่ audience ครอบคลุมผู้เรียก (ปักหมุดก่อน)**

ใครเรียกได้: ลูกค่าย, staff ทุกฝ่าย, Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[Announcement](#schema-announcement)> |

<a id="staff"></a>
## Staff (พี่กลุ่ม / พี่กิจกรรม)

| Method | Path | ใครเรียกได้ | สรุป |
|---|---|---|---|
| `GET` | `/staff/home` | staff ทุกฝ่าย, Admin | หน้าหลักพี่กลุ่ม (2.1) / พี่กิจกรรม (3.3) |
| `GET` | `/schedule` | staff ทุกฝ่าย, Admin | ตารางกิจกรรมหลัก (ลูกค่ายเรียกไม่ได้) |
| `GET` | `/staff/my-group/participants` | พี่กลุ่ม (ฝ่าย GROUP) | น้องในกลุ่มที่ตัวเองดูแล (2.3) |
| `GET` | `/directory` | staff ทุกฝ่าย, Admin | รายชื่อรวม (2.7–2.9, 4.22) — ไม่มีเบอร์ในรายการ |
| `GET` | `/directory/participants/{id}` | staff ทุกฝ่าย, Admin | ข้อมูลน้องเต็ม (2.4) — บันทึก audit kind=view ทุกครั้ง |
| `GET` | `/directory/staff/{id}` | staff ทุกฝ่าย, Admin | ข้อมูล staff เต็ม (2.10) — บันทึก audit kind=view |
| `GET` | `/presence` | staff ทุกฝ่าย, Admin | สถานะในค่าย (2.5, 2.6, 4.5) พร้อมตัวกรอง |

### `GET /staff/home`

**หน้าหลักพี่กลุ่ม (2.1) / พี่กิจกรรม (3.3)**

ใครเรียกได้: staff ทุกฝ่าย, Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [StaffHome](#schema-staffhome) |

### `GET /schedule`

**ตารางกิจกรรมหลัก (ลูกค่ายเรียกไม่ได้)**

ใครเรียกได้: staff ทุกฝ่าย, Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `day` | query | integer |  | ≥ 1 |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[MainActivity](#schema-mainactivity)> |

### `GET /staff/my-group/participants`

**น้องในกลุ่มที่ตัวเองดูแล (2.3)**

ใครเรียกได้: พี่กลุ่ม (ฝ่าย GROUP)

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `q` | query | string |  | ค้นหาชื่อ ชื่อเล่น กลุ่ม หรือฝ่าย |
| `attention` | query | boolean |  | เฉพาะน้องที่มีเรื่องสุขภาพ/อาหาร |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[DirectoryItem](#schema-directoryitem)> |

### `GET /directory`

**รายชื่อรวม (2.7–2.9, 4.22) — ไม่มีเบอร์ในรายการ**

ใครเรียกได้: staff ทุกฝ่าย, Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `type` | query | string (all \| participant \| staff) |  | ค่าเริ่มต้น all |
| `tags` | query | array<[DirectoryTag](#schema-directorytag)> |  |  |
| `groupId` | query | string |  |  |
| `department` | query | [Department](#schema-department) |  |  |
| `q` | query | string |  | ค้นหาชื่อ ชื่อเล่น กลุ่ม หรือฝ่าย |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [DirectoryList](#schema-directorylist) |

### `GET /directory/participants/{id}`

**ข้อมูลน้องเต็ม (2.4) — บันทึก audit kind=view ทุกครั้ง**

ใครเรียกได้: staff ทุกฝ่าย, Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [ParticipantDetail](#schema-participantdetail) |
| 403 | error (ดู Error codes) |

### `GET /directory/staff/{id}`

**ข้อมูล staff เต็ม (2.10) — บันทึก audit kind=view**

ใครเรียกได้: staff ทุกฝ่าย, Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [StaffDetail](#schema-staffdetail) |

### `GET /presence`

**สถานะในค่าย (2.5, 2.6, 4.5) พร้อมตัวกรอง**

ใครเรียกได้: staff ทุกฝ่าย, Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `type` | query | string (participant \| staff) | ✓ |  |
| `groupId` | query | string |  |  |
| `department` | query | [Department](#schema-department) |  |  |
| `status` | query | [PresenceStatus](#schema-presencestatus) |  |  |
| `q` | query | string |  | ค้นหาชื่อ ชื่อเล่น กลุ่ม หรือฝ่าย |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [PresenceList](#schema-presencelist) |

<a id="activity-staff"></a>
## พี่กิจกรรม — กิจกรรมพิเศษ

| Method | Path | ใครเรียกได้ | สรุป |
|---|---|---|---|
| `GET` | `/staff/special-activities` | พี่กิจกรรม (ฝ่าย ACTIVITY), Admin | กิจกรรมพิเศษทั้งหมดรวม draft (3.1) |
| `POST` | `/staff/special-activities` | พี่กิจกรรม (ฝ่าย ACTIVITY), Admin | สร้างกิจกรรมพิเศษ (3.2) — เริ่มเป็น draft |
| `PATCH` | `/staff/special-activities/{id}` | พี่กิจกรรม (ฝ่าย ACTIVITY), Admin |  |
| `POST` | `/staff/special-activities/{id}/open` | พี่กิจกรรม (ฝ่าย ACTIVITY), Admin | เปิดให้น้องเห็น — openedAt=now(), closesAt=openedAt+durationMinutes |
| `POST` | `/staff/special-activities/{id}/close` | พี่กิจกรรม (ฝ่าย ACTIVITY), Admin |  |

### `GET /staff/special-activities`

**กิจกรรมพิเศษทั้งหมดรวม draft (3.1)**

ใครเรียกได้: พี่กิจกรรม (ฝ่าย ACTIVITY), Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `status` | query | [SpecialStatus](#schema-specialstatus) |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[SpecialActivity](#schema-specialactivity)> |

### `POST /staff/special-activities`

**สร้างกิจกรรมพิเศษ (3.2) — เริ่มเป็น draft**

ใครเรียกได้: พี่กิจกรรม (ฝ่าย ACTIVITY), Admin

Request

Content-Type: `application/json`

Body: [SpecialActivityInput](#schema-specialactivityinput)

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [SpecialActivity](#schema-specialactivity) |
| 422 | error (ดู Error codes) |

### `PATCH /staff/special-activities/{id}`


ใครเรียกได้: พี่กิจกรรม (ฝ่าย ACTIVITY), Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [SpecialActivityInput](#schema-specialactivityinput)

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [SpecialActivity](#schema-specialactivity) |

### `POST /staff/special-activities/{id}/open`

**เปิดให้น้องเห็น — openedAt=now(), closesAt=openedAt+durationMinutes**

ใครเรียกได้: พี่กิจกรรม (ฝ่าย ACTIVITY), Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [SpecialActivity](#schema-specialactivity) |
| 409 | error (ดู Error codes) |

### `POST /staff/special-activities/{id}/close`


ใครเรียกได้: พี่กิจกรรม (ฝ่าย ACTIVITY), Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [SpecialActivity](#schema-specialactivity) |

<a id="admin"></a>
## Admin

| Method | Path | ใครเรียกได้ | สรุป |
|---|---|---|---|
| `GET` | `/admin/dashboard` | Admin | หน้าหลัก Admin (4.10) |
| `GET` | `/admin/search` | Admin | ค้นหาในหน้าจัดการ (4.1) — คน กลุ่ม (เมนูค้นฝั่งหน้าเว็บ) |
| `GET` | `/admin/submissions` | Admin | คิวตรวจหลักฐาน (4.2) |
| `GET` | `/admin/submissions/{id}` | Admin |  |
| `POST` | `/admin/submissions/{id}/approve` | Admin | อนุมัติ → สร้าง score event = points ของกิจกรรม |
| `POST` | `/admin/submissions/{id}/reject` | Admin |  |
| `POST` | `/admin/submissions/{id}/allow-resubmit` | Admin |  |
| `GET` | `/admin/checkin-rounds` | Admin |  |
| `POST` | `/admin/checkin-rounds` | Admin |  |
| `GET` | `/admin/checkin-rounds/current` | Admin | รอบปัจจุบัน + ตัวเลข (4.4) |
| `GET` | `/admin/checkin-rounds/{id}/missing` | Admin |  |
| `POST` | `/admin/checkins` | Admin | เช็คชื่อลูกค่ายหรือ staff ด้วยรหัส/สแกน QR (4.4, 4.4b) — สำเร็จแล้วตั้งสถานะ in_camp อัตโนมัติ |
| `DELETE` | `/admin/checkins/{id}` | Admin | ยกเลิกการเช็คชื่อที่ผิด |
| `POST` | `/admin/presence` | Admin | แก้สถานะในค่าย (4.6) — temporarily_out/left_camp ต้องมี note |
| `GET` | `/admin/presence/{type}/{id}/history` | Admin |  |
| `POST` | `/admin/score-batches` | Admin | บันทึกคะแนนหลายกลุ่มครั้งเดียว (4.7 → 4.8) — points พิมพ์เอง ลบ=หัก |
| `GET` | `/admin/scores` | Admin | ประวัติคะแนน (4.9) |
| `POST` | `/admin/scores/{id}/reverse` | Admin | ยกเลิกรายการ (สร้างรายการกลับ ไม่ลบ) |
| `POST` | `/admin/groups/{id}/score-adjustments` | Admin | ปรับคะแนนกลุ่มโดยตรง (4.31) — แก้คะแนนที่ให้ผิด ไม่ผูกกิจกรรม |
| `GET` | `/admin/faculty-results` | Admin | ผลคณะทุกคน + สถานะการประกาศ (4.29) |
| `PUT` | `/admin/faculty-results/{participantId}` | Admin | แก้ผลรายคน (4.30) — ถ้าประกาศแล้ว น้องเห็นทันที |
| `PUT` | `/admin/faculty-reveal` | Admin | ตั้ง/เปลี่ยนเวลาประกาศผลพร้อมกันทุกคน (null = ยกเลิกการตั้งเวลา) |
| `POST` | `/admin/faculty-reveal/now` | Admin | ประกาศทันที (revealAt = now()) |
| `GET` | `/admin/activities` | Admin | ตารางกิจกรรมหลัก (4.11) |
| `POST` | `/admin/activities` | Admin |  |
| `PATCH` | `/admin/activities/{id}` | Admin |  |
| `DELETE` | `/admin/activities/{id}` | Admin |  |
| `GET` | `/admin/special-activities` | Admin | กิจกรรมพิเศษของทุกคน (4.13) |
| `PATCH` | `/admin/special-activities/{id}` | Admin |  |
| `DELETE` | `/admin/special-activities/{id}` | Admin | ลบ (soft delete) |
| `POST` | `/admin/special-activities/{id}/extend` | Admin |  |
| `GET` | `/admin/announcements` | Admin |  |
| `POST` | `/admin/announcements` | Admin | เขียนประกาศ (4.16) — sendLine ส่ง push แบบ async |
| `PATCH` | `/admin/announcements/{id}` | Admin |  |
| `GET` | `/admin/groups` | Admin | ทุกกลุ่ม (4.12, 4.17) |
| `POST` | `/admin/groups` | Admin |  |
| `GET` | `/admin/groups/{id}` | Admin | รายละเอียดกลุ่ม (4.18) |
| `PATCH` | `/admin/groups/{id}` | Admin |  |
| `PUT` | `/admin/groups/{id}/mentor` | Admin | กำหนดพี่กลุ่ม (1 กลุ่ม 1 คน) |
| `POST` | `/admin/participants/{id}/move` | Admin |  |
| `GET` | `/admin/imports/template` | Admin |  |
| `POST` | `/admin/imports/preview` | Admin | ตรวจไฟล์ก่อนนำเข้า (4.19) — ยังไม่เขียนข้อมูล |
| `POST` | `/admin/imports/{id}/commit` | Admin |  |
| `GET` | `/admin/users` | Admin | บัญชีและสิทธิ์ (4.20) |
| `POST` | `/admin/users` | Admin | เพิ่ม staff |
| `PATCH` | `/admin/users/{id}` | Admin | แก้บทบาท ฝ่าย กลุ่มที่ดูแล ระงับบัญชี (4.21) |
| `POST` | `/admin/users/{id}/unlink-line` | Admin |  |
| `GET` | `/admin/participants/{id}` | Admin |  |
| `PATCH` | `/admin/participants/{id}` | Admin | แก้ข้อมูลน้อง (4.23) |
| `POST` | `/admin/participants/{id}/regenerate-code` | Admin |  |
| `GET` | `/admin/staff/{id}` | Admin |  |
| `PATCH` | `/admin/staff/{id}` | Admin |  |
| `GET` | `/admin/reports/{type}` | Admin | รายงาน (4.24) — ทุกการดาวน์โหลดบันทึก audit kind=export |
| `POST` | `/admin/view-as` | Admin | ดูในมุมมองของ user (4.25) — อ่านอย่างเดียว ทุก non-GET ได้ 403 READ_ONLY_IMPERSONATION |
| `DELETE` | `/admin/view-as` | Admin | ออกจากมุมมอง |
| `GET` | `/admin/audit` | Admin | บันทึกการเข้าดูและแก้ไข (4.26) |
| `GET` | `/admin/settings` | Admin |  |
| `PATCH` | `/admin/settings` | Admin | ตั้งค่าค่าย (4.27) + scoreboardVisible / scoresLocked (4.9) |
| `POST` | `/admin/camp/close` | Admin | ปิดค่าย (4.28) — ต้องส่ง confirm ตรงตัว |

### `GET /admin/dashboard`

**หน้าหลัก Admin (4.10)**

ใครเรียกได้: Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [AdminDashboard](#schema-admindashboard) |

### `GET /admin/search`

**ค้นหาในหน้าจัดการ (4.1) — คน กลุ่ม (เมนูค้นฝั่งหน้าเว็บ)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `q` | query | string |  | ค้นหาชื่อ ชื่อเล่น กลุ่ม หรือฝ่าย |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[SearchHit](#schema-searchhit)> |

### `GET /admin/submissions`

**คิวตรวจหลักฐาน (4.2)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `status` | query | string (pending \| approved \| rejected) |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[Submission](#schema-submission)> |

### `GET /admin/submissions/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [Submission](#schema-submission) |

### `POST /admin/submissions/{id}/approve`

**อนุมัติ → สร้าง score event = points ของกิจกรรม**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [Submission](#schema-submission) |
| 423 | error (ดู Error codes) |

### `POST /admin/submissions/{id}/reject`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `reason` | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [Submission](#schema-submission) |

### `POST /admin/submissions/{id}/allow-resubmit`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `GET /admin/checkin-rounds`


ใครเรียกได้: Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[CheckinRound](#schema-checkinround)> |

### `POST /admin/checkin-rounds`


ใครเรียกได้: Admin

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `campDay` | integer | ✓ |  |
| `label` | string | ✓ |  |
| `startsAt` | string (date-time) |  |  |

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [CheckinRound](#schema-checkinround) |

### `GET /admin/checkin-rounds/current`

**รอบปัจจุบัน + ตัวเลข (4.4)**

ใครเรียกได้: Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [CheckinRound](#schema-checkinround) |

### `GET /admin/checkin-rounds/{id}/missing`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |
| `type` | query | string (participant \| staff) |  | ค่าเริ่มต้น participant |
| `groupId` | query | string |  |  |
| `department` | query | [Department](#schema-department) |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[PersonRef](#schema-personref)> |

### `POST /admin/checkins`

**เช็คชื่อลูกค่ายหรือ staff ด้วยรหัส/สแกน QR (4.4, 4.4b) — สำเร็จแล้วตั้งสถานะ in_camp อัตโนมัติ**

ใครเรียกได้: Admin

รหัส CC- = ลูกค่าย, ST- = staff

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `code` | string |  |  |
| `participantId` | string |  |  |
| `staffId` | string |  |  |
| `roundId` | string |  |  |

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [Checkin](#schema-checkin) |
| 404 | error (ดู Error codes) |
| 409 | error (ดู Error codes) |

### `DELETE /admin/checkins/{id}`

**ยกเลิกการเช็คชื่อที่ผิด**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 204 | — |

### `POST /admin/presence`

**แก้สถานะในค่าย (4.6) — temporarily_out/left_camp ต้องมี note**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

Body: [PresenceUpdate](#schema-presenceupdate)

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [PresenceItem](#schema-presenceitem) |
| 422 | error (ดู Error codes) |

### `GET /admin/presence/{type}/{id}/history`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `type` | path | string (participant \| staff) | ✓ |  |
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[PresenceEvent](#schema-presenceevent)> |

### `POST /admin/score-batches`

**บันทึกคะแนนหลายกลุ่มครั้งเดียว (4.7 → 4.8) — points พิมพ์เอง ลบ=หัก**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

Body: [ScoreBatchInput](#schema-scorebatchinput)

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: array<[ScoreEvent](#schema-scoreevent)> |
| 423 | error (ดู Error codes) |

### `GET /admin/scores`

**ประวัติคะแนน (4.9)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `groupId` | query | string |  |  |
| `kind` | query | string (add \| deduct \| reversed) |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[ScoreEvent](#schema-scoreevent)> |

### `POST /admin/scores/{id}/reverse`

**ยกเลิกรายการ (สร้างรายการกลับ ไม่ลบ)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `reason` | string |  |  |

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [ScoreEvent](#schema-scoreevent) |
| 409 | error (ดู Error codes) |
| 423 | error (ดู Error codes) |

### `POST /admin/groups/{id}/score-adjustments`

**ปรับคะแนนกลุ่มโดยตรง (4.31) — แก้คะแนนที่ให้ผิด ไม่ผูกกิจกรรม**

ใครเรียกได้: Admin

ส่ง newTotal หรือ delta อย่างใดอย่างหนึ่ง; server บันทึก score event source=adjustment 1 รายการ; expectedTotal ไม่ตรง → 409 TOTAL_CHANGED

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [ScoreAdjustmentInput](#schema-scoreadjustmentinput)

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [ScoreEvent](#schema-scoreevent) |
| 409 | error (ดู Error codes) |
| 422 | error (ดู Error codes) |
| 423 | error (ดู Error codes) |

### `GET /admin/faculty-results`

**ผลคณะทุกคน + สถานะการประกาศ (4.29)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `groupId` | query | string |  |  |
| `has` | query | string (all \| with \| missing) |  |  |
| `q` | query | string |  | ค้นหาชื่อ ชื่อเล่น กลุ่ม หรือฝ่าย |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [AdminFacultyList](#schema-adminfacultylist) |

### `PUT /admin/faculty-results/{participantId}`

**แก้ผลรายคน (4.30) — ถ้าประกาศแล้ว น้องเห็นทันที**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `participantId` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [FacultyTriple](#schema-facultytriple)

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `PUT /admin/faculty-reveal`

**ตั้ง/เปลี่ยนเวลาประกาศผลพร้อมกันทุกคน (null = ยกเลิกการตั้งเวลา)**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `revealAt` | string \| null (date-time) |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `POST /admin/faculty-reveal/now`

**ประกาศทันที (revealAt = now())**

ใครเรียกได้: Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `GET /admin/activities`

**ตารางกิจกรรมหลัก (4.11)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `day` | query | integer |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[MainActivity](#schema-mainactivity)> |

### `POST /admin/activities`


ใครเรียกได้: Admin

Request

Content-Type: `application/json`

Body: [MainActivityInput](#schema-mainactivityinput)

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [MainActivity](#schema-mainactivity) |

### `PATCH /admin/activities/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [MainActivityInput](#schema-mainactivityinput)

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [MainActivity](#schema-mainactivity) |

### `DELETE /admin/activities/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 204 | — |

### `GET /admin/special-activities`

**กิจกรรมพิเศษของทุกคน (4.13)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `status` | query | [SpecialStatus](#schema-specialstatus) |  |  |
| `createdBy` | query | string |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[SpecialActivity](#schema-specialactivity)> |

### `PATCH /admin/special-activities/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [SpecialActivityInput](#schema-specialactivityinput)

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `DELETE /admin/special-activities/{id}`

**ลบ (soft delete)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 204 | — |

### `POST /admin/special-activities/{id}/extend`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `minutes` | integer | ✓ | ≥ 1 |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [SpecialActivity](#schema-specialactivity) |

### `GET /admin/announcements`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `status` | query | string (draft \| published) |  |  |
| `pinned` | query | boolean |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[Announcement](#schema-announcement)> |

### `POST /admin/announcements`

**เขียนประกาศ (4.16) — sendLine ส่ง push แบบ async**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

Body: [AnnouncementInput](#schema-announcementinput)

Responses

| HTTP | ผล |
|---|---|
| 201 | `data`: [Announcement](#schema-announcement) |

### `PATCH /admin/announcements/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [AnnouncementInput](#schema-announcementinput)

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `GET /admin/groups`

**ทุกกลุ่ม (4.12, 4.17)**

ใครเรียกได้: Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[AdminGroup](#schema-admingroup)> |

### `POST /admin/groups`


ใครเรียกได้: Admin

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `code` | string | ✓ |  |
| `name` | string | ✓ |  |
| `color` | string |  |  |

Responses

| HTTP | ผล |
|---|---|
| 201 | — |

### `GET /admin/groups/{id}`

**รายละเอียดกลุ่ม (4.18)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [AdminGroupDetail](#schema-admingroupdetail) |

### `PATCH /admin/groups/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `name` | string |  |  |
| `color` | string |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `PUT /admin/groups/{id}/mentor`

**กำหนดพี่กลุ่ม (1 กลุ่ม 1 คน)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `userId` | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |
| 409 | error (ดู Error codes) |

### `POST /admin/participants/{id}/move`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `groupId` | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `GET /admin/imports/template`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `type` | query | [ImportType](#schema-importtype) | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | application/vnd.openxmlformats-officedocument.spreadsheetml.sheet |

### `POST /admin/imports/preview`

**ตรวจไฟล์ก่อนนำเข้า (4.19) — ยังไม่เขียนข้อมูล**

ใครเรียกได้: Admin

Request

Content-Type: `multipart/form-data`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `type` | [ImportType](#schema-importtype) | ✓ |  |
| `file` | string (binary) | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [ImportPreview](#schema-importpreview) |

### `POST /admin/imports/{id}/commit`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `generateCodes` | boolean |  | ค่าเริ่มต้น True |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: object |

### `GET /admin/users`

**บัญชีและสิทธิ์ (4.20)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `type` | query | string (staff \| participant) |  |  |
| `department` | query | [Department](#schema-department) |  |  |
| `filter` | query | string (all \| admin \| unlinked \| suspended) |  |  |
| `q` | query | string |  | ค้นหาชื่อ ชื่อเล่น กลุ่ม หรือฝ่าย |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[AdminUser](#schema-adminuser)> |

### `POST /admin/users`

**เพิ่ม staff**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

Body: [StaffInput](#schema-staffinput)

Responses

| HTTP | ผล |
|---|---|
| 201 | — |

### `PATCH /admin/users/{id}`

**แก้บทบาท ฝ่าย กลุ่มที่ดูแล ระงับบัญชี (4.21)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `role` | string (staff \| admin) |  |  |
| `departments` | array<[Department](#schema-department)> |  |  |
| `groupId` | string \| null |  |  |
| `suspended` | boolean |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `POST /admin/users/{id}/unlink-line`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `GET /admin/participants/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [ParticipantDetail](#schema-participantdetail) |

### `PATCH /admin/participants/{id}`

**แก้ข้อมูลน้อง (4.23)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [PersonalInfoInput](#schema-personalinfoinput)

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `POST /admin/participants/{id}/regenerate-code`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: object |

### `GET /admin/staff/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [StaffDetail](#schema-staffdetail) |

### `PATCH /admin/staff/{id}`


ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `id` | path | string | ✓ |  |

Request

Content-Type: `application/json`

Body: [PersonalInfoInput](#schema-personalinfoinput)

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `GET /admin/reports/{type}`

**รายงาน (4.24) — ทุกการดาวน์โหลดบันทึก audit kind=export**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `type` | path | string (meals \| medical \| scores \| roster \| checkins) | ✓ |  |
| `format` | query | string (json \| xlsx) |  | ค่าเริ่มต้น json |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `POST /admin/view-as`

**ดูในมุมมองของ user (4.25) — อ่านอย่างเดียว ทุก non-GET ได้ 403 READ_ONLY_IMPERSONATION**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `userId` | string | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [Me](#schema-me) |

### `DELETE /admin/view-as`

**ออกจากมุมมอง**

ใครเรียกได้: Admin

Responses

| HTTP | ผล |
|---|---|
| 204 | — |

### `GET /admin/audit`

**บันทึกการเข้าดูและแก้ไข (4.26)**

ใครเรียกได้: Admin

Parameters

| ชื่อ | อยู่ที่ | type | บังคับ | หมายเหตุ |
|---|---|---|---|---|
| `kind` | query | string (view \| change \| export \| auth) |  |  |
| `category` | query | string (health \| contact \| export) |  |  |
| `q` | query | string |  | ค้นหาชื่อ ชื่อเล่น กลุ่ม หรือฝ่าย |
| `cursor` | query | string |  |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: array<[AuditLog](#schema-auditlog)> |

### `GET /admin/settings`


ใครเรียกได้: Admin

Responses

| HTTP | ผล |
|---|---|
| 200 | `data`: [CampSettings](#schema-campsettings) |

### `PATCH /admin/settings`

**ตั้งค่าค่าย (4.27) + scoreboardVisible / scoresLocked (4.9)**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

Body: [CampSettings](#schema-campsettings)

Responses

| HTTP | ผล |
|---|---|
| 200 | — |

### `POST /admin/camp/close`

**ปิดค่าย (4.28) — ต้องส่ง confirm ตรงตัว**

ใครเรียกได้: Admin

Request

Content-Type: `application/json`

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `confirm` | string = "ปิดค่าย26" | ✓ |  |

Responses

| HTTP | ผล |
|---|---|
| 200 | — |
| 422 | error (ดู Error codes) |

<a id="schemas"></a>
## Schemas

<a id="schema-meta"></a>
### Meta

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `serverTime` | string (date-time) | ✓ | ใช้คำนวณ offset นาฬิกาฝั่งหน้าเว็บ |

<a id="schema-errorenvelope"></a>
### ErrorEnvelope

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `error` | object |  |  |

<a id="schema-department"></a>
### Department
enum: `GROUP`, `ACTIVITY`, `WELFARE`, `NURSE`, `ACADEMIC`, `ORGANIZER`

<a id="schema-presencestatus"></a>
### PresenceStatus
enum: `not_arrived`, `in_camp`, `temporarily_out`, `left_camp`

<a id="schema-specialstatus"></a>
### SpecialStatus
enum: `draft`, `open`, `closed`

<a id="schema-directorytag"></a>
### DirectoryTag
enum: `halal`, `vegetarian`, `seafood_allergy`, `nut_allergy`, `food_allergy`, `medical_condition`, `drug_allergy`

<a id="schema-importtype"></a>
### ImportType
enum: `participants`, `staff`, `faculty_results`

<a id="schema-user"></a>
### User

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `displayName` | string |  |  |
| `pictureUrl` | string |  |  |
| `role` | string (participant \| staff \| admin) |  |  |

<a id="schema-me"></a>
### Me

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `user` | [User](#schema-user) |  |  |
| `linked` | boolean |  | participant ผูกรหัสแล้วหรือยัง |
| `impersonating` | object \| null |  |  |
| `participant` | object \| null |  |  |
| `staff` | object \| null |  |  |
| `features` | object |  |  |

<a id="schema-meenvelope"></a>
### MeEnvelope

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `data` | [Me](#schema-me) |  |  |
| `meta` | [Meta](#schema-meta) |  |  |

<a id="schema-linkrequest"></a>
### LinkRequest

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `code` | string | ✓ | รูปแบบ `^CC-[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{5}$` |

<a id="schema-linkpreview"></a>
### LinkPreview

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `firstName` | string |  |  |
| `lastName` | string |  |  |
| `nickname` | string |  |  |
| `school` | string |  |  |
| `groupName` | string |  |  |
| `maskedCode` | string |  |  |

<a id="schema-groupref"></a>
### GroupRef

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `code` | string |  |  |
| `name` | string |  |  |
| `color` | string |  |  |

<a id="schema-personref"></a>
### PersonRef

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `type` | string (participant \| staff) |  |  |
| `name` | string |  |  |
| `nickname` | string |  |  |
| `groupName` | string |  |  |
| `department` | string |  |  |

<a id="schema-facultytriple"></a>
### FacultyTriple

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `faculty1` | string \| null |  |  |
| `faculty2` | string \| null |  |  |
| `faculty3` | string \| null |  |  |

<a id="schema-myfacultyresults"></a>
### MyFacultyResults

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `status` | string (pending \| revealed) | ✓ |  |
| `revealAt` | string \| null (date-time) |  | มีเมื่อ pending และ admin ตั้งเวลาไว้ |
| `revealedAt` | string \| null (date-time) |  |  |
| `results` | [FacultyTriple](#schema-facultytriple) \| null |  | ไม่มี field นี้เลยตอน pending |

<a id="schema-mygroup"></a>
### MyGroup

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `group` | [GroupRef](#schema-groupref) |  |  |
| `totalScore` | integer |  |  |
| `rank` | integer \| null |  | null ถ้าซ่อนอันดับ |
| `mentor` | object |  |  |
| `members` | array<[FriendProfile](#schema-friendprofile)> |  |  |

<a id="schema-friendprofile"></a>
### FriendProfile

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `userId` | string |  |  |
| `firstName` | string |  |  |
| `nickname` | string |  |  |
| `school` | string |  |  |
| `grade` | string |  |  |
| `pictureUrl` | string |  |  |

<a id="schema-specialactivity"></a>
### SpecialActivity

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `title` | string |  |  |
| `details` | string |  |  |
| `points` | integer |  |  |
| `durationMinutes` | integer |  |  |
| `evidenceTypes` | array<string (IMAGE \| TEXT)> |  |  |
| `status` | [SpecialStatus](#schema-specialstatus) |  |  |
| `openedAt` | string \| null (date-time) |  |  |
| `closesAt` | string \| null (date-time) |  |  |
| `createdBy` | object |  |  |
| `submittedGroups` | integer |  | staff/admin เท่านั้น |
| `totalGroups` | integer |  |  |
| `mySubmission` | [Submission](#schema-submission) \| null |  | participant — การส่งของกลุ่มตัวเอง |

<a id="schema-specialactivityinput"></a>
### SpecialActivityInput

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `title` | string | ✓ | ยาวไม่เกิน 120 |
| `details` | string |  | ยาวไม่เกิน 2000 |
| `points` | integer | ✓ | ≥ 1 |
| `durationMinutes` | integer | ✓ | ชั่วโมง×60 + นาที · ≥ 1 |
| `evidenceTypes` | array<string (IMAGE \| TEXT)> | ✓ |  |

<a id="schema-submission"></a>
### Submission

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `specialActivity` | object |  |  |
| `group` | [GroupRef](#schema-groupref) |  |  |
| `submittedBy` | object |  |  |
| `text` | string \| null |  |  |
| `imageUrls` | array<string> |  |  |
| `status` | string (pending \| approved \| rejected) |  |  |
| `rejectReason` | string \| null |  |  |
| `canResubmit` | boolean |  |  |
| `createdAt` | string (date-time) |  |  |
| `reviewedAt` | string \| null (date-time) |  |  |

<a id="schema-scoreboard"></a>
### Scoreboard

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `visible` | boolean |  |  |
| `entries` | array<object> |  |  |

<a id="schema-announcement"></a>
### Announcement

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `title` | string |  |  |
| `message` | string |  |  |
| `status` | string (draft \| published) |  |  |
| `pinned` | boolean |  |  |
| `audience` | string (all \| participants \| staff \| groups \| departments) |  |  |
| `audienceGroupIds` | array<string> |  |  |
| `audienceDepartments` | array<[Department](#schema-department)> |  |  |
| `sendLine` | boolean |  |  |
| `deliveryStatus` | string (none \| pending \| sent \| failed) |  |  |
| `recipientCount` | integer |  |  |
| `createdByName` | string |  |  |
| `publishedAt` | string \| null (date-time) |  |  |

<a id="schema-announcementinput"></a>
### AnnouncementInput

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `title` | string | ✓ |  |
| `message` | string | ✓ |  |
| `status` | string (draft \| published) |  | ค่าเริ่มต้น published |
| `pinned` | boolean |  | ค่าเริ่มต้น False |
| `audience` | string (all \| participants \| staff \| groups \| departments) | ✓ |  |
| `audienceGroupIds` | array<string> |  |  |
| `audienceDepartments` | array<[Department](#schema-department)> |  |  |
| `sendLine` | boolean |  | ค่าเริ่มต้น True |

<a id="schema-staffhome"></a>
### StaffHome

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `greetingName` | string |  |  |
| `myGroup` | object \| null |  | ฝ่าย GROUP |
| `special` | object \| null |  | ฝ่าย ACTIVITY |
| `presenceSummary` | object |  |  |
| `nextActivity` | [MainActivity](#schema-mainactivity) \| null |  |  |

<a id="schema-mainactivity"></a>
### MainActivity

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `name` | string |  |  |
| `campDay` | integer |  |  |
| `startsAt` | string (date-time) |  |  |
| `endsAt` | string (date-time) |  |  |
| `location` | string |  |  |
| `responsibleDepartments` | array<[Department](#schema-department)> |  |  |
| `staffNotes` | string |  |  |
| `status` | string (draft \| published \| cancelled) |  |  |

<a id="schema-mainactivityinput"></a>
### MainActivityInput

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `name` | string | ✓ |  |
| `campDay` | integer | ✓ |  |
| `startsAt` | string (date-time) | ✓ |  |
| `endsAt` | string (date-time) | ✓ |  |
| `location` | string |  |  |
| `responsibleDepartments` | array<[Department](#schema-department)> |  |  |
| `staffNotes` | string |  |  |
| `status` | string (draft \| published \| cancelled) |  |  |

<a id="schema-directoryitem"></a>
### DirectoryItem
ไม่มีเบอร์ ผู้ติดต่อฉุกเฉิน หรือรหัสประจำตัว

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `type` | string (participant \| staff) |  |  |
| `name` | string |  |  |
| `nickname` | string |  |  |
| `groupName` | string \| null |  |  |
| `departments` | array<[Department](#schema-department)> |  |  |
| `tags` | array<[DirectoryTag](#schema-directorytag)> |  |  |
| `pictureUrl` | string |  |  |

<a id="schema-directorylist"></a>
### DirectoryList

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `total` | integer |  |  |
| `counts` | object |  | จำนวนต่อ tag สำหรับ chip ตัวกรอง |
| `mealSummary` | object \| null |  | type=all เท่านั้น |
| `items` | array<[DirectoryItem](#schema-directoryitem)> |  |  |

<a id="schema-mealcount"></a>
### MealCount

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `total` | integer |  |  |
| `participants` | integer |  |  |
| `staff` | integer |  |  |

<a id="schema-personalinfo"></a>
### PersonalInfo

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `firstName` | string |  |  |
| `lastName` | string |  |  |
| `nickname` | string |  |  |
| `phone` | string |  |  |
| `emergencyContactName` | string |  |  |
| `emergencyContactPhone` | string |  |  |
| `religion` | string |  |  |
| `dietType` | string (none \| halal \| vegetarian \| jay) |  |  |
| `foodAllergies` | string |  |  |
| `medicalConditions` | string |  |  |
| `drugAllergies` | string |  |  |

<a id="schema-personalinfoinput"></a>
### PersonalInfoInput

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `firstName` | string |  |  |
| `lastName` | string |  |  |
| `nickname` | string |  |  |
| `phone` | string |  |  |
| `emergencyContactName` | string |  |  |
| `emergencyContactPhone` | string |  |  |
| `religion` | string |  |  |
| `dietType` | string (none \| halal \| vegetarian \| jay) |  |  |
| `foodAllergies` | string |  |  |
| `medicalConditions` | string |  |  |
| `drugAllergies` | string |  |  |
| `school` | string |  |  |
| `grade` | string |  |  |
| `faculty` | string |  |  |
| `academicYear` | integer |  |  |

<a id="schema-participantdetail"></a>
### ParticipantDetail

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `firstName` | string |  |  |
| `lastName` | string |  |  |
| `nickname` | string |  |  |
| `phone` | string |  |  |
| `emergencyContactName` | string |  |  |
| `emergencyContactPhone` | string |  |  |
| `religion` | string |  |  |
| `dietType` | string (none \| halal \| vegetarian \| jay) |  |  |
| `foodAllergies` | string |  |  |
| `medicalConditions` | string |  |  |
| `drugAllergies` | string |  |  |
| `id` | string |  |  |
| `school` | string |  |  |
| `grade` | string |  |  |
| `group` | [GroupRef](#schema-groupref) |  |  |
| `camperCode` | string |  | admin เท่านั้น |
| `lineLinkedAt` | string \| null (date-time) |  | admin เท่านั้น |
| `presence` | [PresenceItem](#schema-presenceitem) |  |  |

<a id="schema-staffdetail"></a>
### StaffDetail

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `firstName` | string |  |  |
| `lastName` | string |  |  |
| `nickname` | string |  |  |
| `phone` | string |  |  |
| `emergencyContactName` | string |  |  |
| `emergencyContactPhone` | string |  |  |
| `religion` | string |  |  |
| `dietType` | string (none \| halal \| vegetarian \| jay) |  |  |
| `foodAllergies` | string |  |  |
| `medicalConditions` | string |  |  |
| `drugAllergies` | string |  |  |
| `id` | string |  |  |
| `faculty` | string |  |  |
| `academicYear` | integer |  |  |
| `departments` | array<[Department](#schema-department)> |  |  |
| `staffCode` | string |  | admin หรือเจ้าของเท่านั้น |
| `group` | [GroupRef](#schema-groupref) \| null |  |  |
| `presence` | [PresenceItem](#schema-presenceitem) |  |  |

<a id="schema-presenceitem"></a>
### PresenceItem

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `subject` | [PersonRef](#schema-personref) |  |  |
| `status` | [PresenceStatus](#schema-presencestatus) |  |  |
| `note` | string \| null |  |  |
| `updatedAt` | string (date-time) |  |  |
| `updatedByName` | string |  |  |
| `source` | string (admin \| checkin) |  |  |

<a id="schema-presencelist"></a>
### PresenceList

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `summary` | object |  |  |
| `items` | array<[PresenceItem](#schema-presenceitem)> |  |  |

<a id="schema-presenceupdate"></a>
### PresenceUpdate

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `subjectType` | string (participant \| staff) | ✓ |  |
| `subjectId` | string | ✓ |  |
| `status` | [PresenceStatus](#schema-presencestatus) | ✓ |  |
| `note` | string |  | บังคับเมื่อ temporarily_out / left_camp |

<a id="schema-presenceevent"></a>
### PresenceEvent

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `status` | [PresenceStatus](#schema-presencestatus) |  |  |
| `note` | string \| null |  |  |
| `source` | string |  |  |
| `createdByName` | string |  |  |
| `createdAt` | string (date-time) |  |  |

<a id="schema-checkinround"></a>
### CheckinRound

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `campDay` | integer |  |  |
| `label` | string |  |  |
| `startsAt` | string (date-time) |  |  |
| `participants` | object |  |  |
| `staff` | object |  |  |

<a id="schema-checkin"></a>
### Checkin

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `roundId` | string |  |  |
| `subject` | [PersonRef](#schema-personref) |  |  |
| `createdAt` | string (date-time) |  |  |

<a id="schema-scorebatchinput"></a>
### ScoreBatchInput

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `activityId` | string \| null |  |  |
| `reason` | string |  |  |
| `entries` | array<object> | ✓ |  |

<a id="schema-scoreadjustmentinput"></a>
### ScoreAdjustmentInput

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `newTotal` | integer |  | คะแนนรวมที่ต้องการ (ใช้อย่างใดอย่างหนึ่งกับ delta) |
| `delta` | integer |  | ห้ามเป็น 0 |
| `expectedTotal` | integer | ✓ | คะแนนรวมที่ admin เห็นตอนเปิดหน้า กันการแก้ทับกัน |
| `reason` | string | ✓ |  |

<a id="schema-scoreevent"></a>
### ScoreEvent

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `batchId` | string \| null |  |  |
| `group` | [GroupRef](#schema-groupref) |  |  |
| `points` | integer |  |  |
| `reason` | string |  |  |
| `source` | string (manual \| submission \| reversal \| adjustment) |  |  |
| `activityName` | string \| null |  |  |
| `reversalOf` | string \| null |  |  |
| `reversedBy` | string \| null |  | id ของรายการที่ยกเลิกรายการนี้ |
| `createdByName` | string |  |  |
| `createdAt` | string (date-time) |  |  |

<a id="schema-adminfacultylist"></a>
### AdminFacultyList

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `reveal` | object |  |  |
| `summary` | object |  |  |
| `items` | array<object> |  |  |

<a id="schema-admindashboard"></a>
### AdminDashboard

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `campDay` | integer |  |  |
| `presence` | object |  |  |
| `currentCheckinRound` | [CheckinRound](#schema-checkinround) \| null |  |  |
| `missingByGroup` | array<object> |  |  |
| `missingStaff` | integer |  | staff ที่ยังไม่เช็คชื่อในรอบปัจจุบัน |
| `pendingSubmissions` | integer |  |  |
| `oldestPendingAt` | string \| null (date-time) |  |  |
| `currentActivity` | [MainActivity](#schema-mainactivity) \| null |  |  |

<a id="schema-searchhit"></a>
### SearchHit

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `type` | string (participant \| staff \| group) |  |  |
| `id` | string |  |  |
| `title` | string |  |  |
| `subtitle` | string |  |  |

<a id="schema-admingroup"></a>
### AdminGroup

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `group` | [GroupRef](#schema-groupref) |  |  |
| `mentor` | object \| null |  |  |
| `participantCount` | integer |  |  |
| `inCampCount` | integer |  |  |
| `totalScore` | integer |  |  |
| `rank` | integer |  |  |

<a id="schema-admingroupdetail"></a>
### AdminGroupDetail

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `group` | [GroupRef](#schema-groupref) |  |  |
| `mentor` | object \| null |  |  |
| `participantCount` | integer |  |  |
| `inCampCount` | integer |  |  |
| `totalScore` | integer |  |  |
| `rank` | integer |  |  |
| `members` | array<[DirectoryItem](#schema-directoryitem)> |  |  |

<a id="schema-importpreview"></a>
### ImportPreview

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `importId` | string |  |  |
| `type` | [ImportType](#schema-importtype) |  |  |
| `total` | integer |  |  |
| `toCreate` | integer |  |  |
| `toUpdate` | integer |  |  |
| `errors` | array<object> |  |  |

<a id="schema-adminuser"></a>
### AdminUser

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `name` | string |  |  |
| `role` | string (participant \| staff \| admin) |  |  |
| `departments` | array<[Department](#schema-department)> |  |  |
| `group` | [GroupRef](#schema-groupref) \| null |  |  |
| `lineLinked` | boolean |  |  |
| `lineDisplayName` | string \| null |  |  |
| `suspended` | boolean |  |  |

<a id="schema-staffinput"></a>
### StaffInput

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `firstName` | string |  |  |
| `lastName` | string |  |  |
| `nickname` | string |  |  |
| `phone` | string |  |  |
| `emergencyContactName` | string |  |  |
| `emergencyContactPhone` | string |  |  |
| `religion` | string |  |  |
| `dietType` | string (none \| halal \| vegetarian \| jay) |  |  |
| `foodAllergies` | string |  |  |
| `medicalConditions` | string |  |  |
| `drugAllergies` | string |  |  |
| `faculty` | string |  |  |
| `academicYear` | integer |  |  |
| `departments` | array<[Department](#schema-department)> | ✓ |  |
| `role` | string (staff \| admin) |  | ค่าเริ่มต้น staff |

<a id="schema-auditlog"></a>
### AuditLog

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `id` | string |  |  |
| `kind` | string (view \| change \| export \| auth) |  |  |
| `action` | string |  |  |
| `actorName` | string |  |  |
| `actorRole` | string |  |  |
| `impersonatingName` | string \| null |  |  |
| `targetType` | string |  |  |
| `targetName` | string |  |  |
| `category` | string \| null |  |  |
| `createdAt` | string (date-time) |  |  |

<a id="schema-campsettings"></a>
### CampSettings

| field | type | บังคับ | หมายเหตุ |
|---|---|---|---|
| `campName` | string |  |  |
| `startsOn` | string (date) |  |  |
| `endsOn` | string (date) |  |  |
| `emergencyPhone` | string |  |  |
| `checkinRoundsPerDay` | integer |  |  |
| `scoreboardVisible` | boolean |  |  |
| `scoresLocked` | boolean |  |  |
| `features` | object |  |  |
| `personalDataRetentionDays` | integer |  |  |
| `closedAt` | string \| null (date-time) |  |  |

### `GET /admin/link-requests`
Admin only. Returns pending staff requests with roster, LINE display name and proposed role, oldest first.

### `POST /admin/link-requests/{id}/approve`
Admin only. Verify the requester in person before linking. Returns 204 and invalidates the old session, or 404 for stale requests.

### `POST /admin/link-requests/{id}/reject`
Admin only. Dismiss the current request without linking. Returns 204 or 404 if stale.
