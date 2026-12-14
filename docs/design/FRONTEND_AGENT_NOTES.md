# AGENTS.md — CUCM 26 Backend

> ไฟล์นี้เป็นคำสั่งสำหรับ AI coding agent (Claude Code, Codex, Cursor ฯลฯ) ที่ทำงานใน **repo backend** ของค่ายจุฬาฯ-เชียงใหม่ ครั้งที่ 26
> วางไฟล์นี้ไว้ที่ root ของ repo backend (ถ้าใช้ Claude Code ให้ตั้งชื่อเป็น `CLAUDE.md` หรือ copy ไปอีกชื่อก็ได้)
> วางไฟล์อ้างอิงไว้ที่ `docs/design/`: `BACKEND_HANDOFF.md`, `openapi.yaml`, `SCREEN_FEATURES.md` (และ `FRONTEND_HANDOFF.md` ถ้าต้องการดูฝั่งหน้าเว็บ)

---

## 1. บริบท

- แอป LINE LIFF สำหรับค่าย มี 4 role: **ลูกค่าย** (`participant`), **พี่กลุ่ม** (`staff` + ฝ่าย `GROUP`), **พี่กิจกรรม** (`staff` + ฝ่าย `ACTIVITY`), **Admin** (`admin`)
- Backend: **Go + Fiber**, เป็น **monolith ตัวเดียว** (ไม่ใช่ microservice) + ฐานข้อมูล 1 ตัว + object storage สำหรับรูปหลักฐาน
- Frontend (repo `chula-chiangmai-camp-2026-frontend`, React + TanStack Query) เรียก API ผ่าน `/api/*` ด้วย cookie `camp_session`
- ดีไซน์ใหม่เปลี่ยนเยอะจากโค้ดเดิม: เลิกลงทะเบียนในแอป (นำเข้า Excel แทน), ลบ Buddy, เพิ่มกิจกรรมพิเศษ/หลักฐาน, สถานะในค่าย, เช็คชื่อน้อง+staff, ผลคณะ, audit log ฯลฯ

## 2. แหล่งความจริง (อ่านก่อนเขียนโค้ด)

ลำดับความสำคัญเมื่อข้อมูลขัดกัน:
1. **คำสั่งจากคนในแชต**
2. `docs/design/openapi.yaml` — **สัญญา API** (path, method, request/response shape, error code) ห้ามเปลี่ยนโดยไม่บอก
3. `docs/design/BACKEND_HANDOFF.md` — กฎธุรกิจ, ตารางสิทธิ์, โมเดลข้อมูล (SQL เป็นตัวอย่าง PostgreSQL ปรับตาม DB จริงได้)
4. `docs/design/SCREEN_FEATURES.md` — หน้าจอแต่ละหน้าทำอะไร (ใช้ตอนไม่แน่ใจว่า field ไหนจำเป็น)
5. โค้ดที่มีอยู่ใน repo — **ทำตาม convention เดิม** (โครง package, ชื่อ error, logger, วิธีเขียน migration/test)

ถ้า openapi กับ handoff ขัดกันหรือขาด ให้ **หยุดถาม** ไม่เดาเอง และจดไว้ในข้อ 9

## 3. ก่อนเริ่มงานทุกครั้ง

1. สำรวจ repo: โครงโฟลเดอร์, `go.mod`, วิธีรัน (Makefile / docker-compose / README), DB ที่ใช้, เครื่องมือ migration, test ที่มี
2. หาโค้ดที่เกี่ยวกับ endpoint เดิม: `/auth/line`, `/me`, `/register`, `/groups/me`, `/scoreboard`, `/buddy/*`, `/activities`, `/announcements`, `/admin/*`
3. รัน test ทั้งหมดให้ผ่านก่อนแก้ (ถ้าเดิมไม่ผ่าน ให้รายงาน ไม่ต้องแก้เอง)
4. เขียนแผนสั้น ๆ ของ milestone ที่จะทำ แล้วค่อยลงมือ

## 4. กฎที่ห้ามละเมิด

**สิทธิ์และความปลอดภัย**
- ตรวจสิทธิ์ที่ server **ทุก endpoint** ผ่าน middleware กลาง (role, ฝ่าย, กลุ่มที่ดูแล, impersonation) + handler ตรวจความเป็นเจ้าของ — ห้ามพึ่งการซ่อนปุ่มฝั่งหน้าเว็บ
- `x-roles` ใน openapi คือสิทธิ์ขั้นต่ำ; `staff:GROUP` = staff ที่มีฝ่าย GROUP, `staff:ACTIVITY` = มีฝ่าย ACTIVITY; admin ผ่านทุกอย่าง
- **view-as (impersonation) อ่านอย่างเดียว**: ทุก method ที่ไม่ใช่ GET → `403 READ_ONLY_IMPERSONATION`
- รายการ directory **ห้ามมี** เบอร์ / ผู้ติดต่อฉุกเฉิน / รหัสประจำตัว — มีเฉพาะในหน้ารายละเอียด และเปิดดูแล้วต้องเขียน audit log
- รหัส `CC-`/`ST-` สุ่มด้วย `crypto/rand`, ตัวอักษร `ABCDEFGHJKMNPQRSTUVWXYZ23456789`, unique; `/link/*` ต้องจำกัดการลองผิด (ต่อบัญชี + ต่อ IP) → `429 TOO_MANY_ATTEMPTS`
- ห้าม log ID token, cookie, เบอร์โทร, ข้อมูลสุขภาพ ลง application log
- ห้ามใส่ secret ลงโค้ดหรือ commit (ใช้ env)

**เวลา**
- ใช้เวลาเซิร์ฟเวอร์เท่านั้น (`now()` ของ DB หรือ clock ที่ inject ได้เพื่อ test) — **ห้ามรับเวลาจาก client** มาตัดสินอะไร
- ทุก response สำเร็จ: `{ "data": ..., "meta": { "serverTime": "<RFC3339>" } }`; error: `{ "error": { "code", "message", "requestId", "details" } }`

**ข้อมูลที่ยังไม่ถึงเวลา — กรองที่ query**
- กิจกรรมพิเศษ `draft` ห้ามส่งให้ `participant` ทุก endpoint
- ผลคณะห้ามส่งให้ `participant` ก่อน `faculty_reveal_at` (response ต้องไม่มี field `results` เลย)
- `scoreboard_visible = false` → participant ได้ `{ visible: false, entries: [] }`

**ประวัติแบบเพิ่มอย่างเดียว (append-only)**
- คะแนน: ยกเลิก = สร้างรายการกลับ (`reversal_of`), ปรับคะแนนโดยตรง = สร้างรายการ `source='adjustment'` — **ห้าม UPDATE/DELETE แถวคะแนน**
- สถานะในค่าย, เช็คชื่อ (ยกเลิก = ตั้ง `cancelled_at`), audit log — ห้ามลบ
- งานที่ต้องสำเร็จพร้อมกันทำใน **transaction เดียว** (อนุมัติหลักฐาน + คะแนน, เช็คชื่อ + presence, เปลี่ยนแปลง + audit log)

**ฐานข้อมูล**
- ทุกการเปลี่ยน schema ทำผ่าน migration ใหม่ (ห้ามแก้ migration เก่าที่รันไปแล้ว) และมี down migration ถ้าเครื่องมือรองรับ
- การลบตาราง Buddy / คอลัมน์ register: ทำเป็น migration แยก **ไว้ milestone ท้าย ๆ** และถามคนก่อนรันกับข้อมูลจริง
- ห้ามรัน migration / คำสั่งลบข้อมูลกับ DB ที่ไม่ใช่ local/test โดยไม่ได้รับอนุญาต

## 5. ลำดับงาน (milestones)

ทำทีละ milestone, แต่ละอันต้องมี test และ build ผ่านก่อนไปอันถัดไป ส่วนไหนของ openapi ทำแล้วให้ติ๊กใน checklist ข้อ 8

| # | งาน | endpoint หลัก (ดู openapi) | ต้องผ่านอะไร |
|---|---|---|---|
| M0 | พื้นฐาน: `meta.serverTime` ใน envelope, middleware สิทธิ์ (role + ฝ่าย + กลุ่ม + impersonation), error codes ตาม openapi, helper audit log, clock ที่ inject ได้ | — | test middleware: role ผิด → 403, impersonation + POST → 403 |
| M1 | Schema ใหม่ + import Excel (ลูกค่าย/staff/ผลคณะ) + สร้างรหัส `CC-`/`ST-` | `/admin/imports/*` | preview ไม่เขียนข้อมูล; commit เขียนเฉพาะแถวที่ผ่าน; รหัส unique ไม่มีตัวต้องห้าม |
| M2 | ผูก LINE ด้วยรหัส + ขยาย `/me` | `/link/preview`, `/link/confirm`, `/me` | rate limit 429; รหัสถูกผูกแล้ว → 409; `/me` มี `linked`, `staff.departments`, `staffCode` |
| M3 | ลูกค่าย: กลุ่ม/เพื่อน, scoreboard ใหม่, ประกาศตาม audience | `/groups/me*`, `/scoreboard`, `/announcements` | เพื่อนไม่มีเบอร์/สุขภาพ; ซ่อนอันดับทำงาน |
| M4 | กิจกรรมพิเศษ + ส่งหลักฐาน + ตรวจ | `/special-activities*`, `/staff/special-activities*`, `/admin/special-activities*`, `/admin/submissions*` | draft ไม่หลุดถึง participant; `closesAt = openedAt + duration` ตอนเปิด; ส่งหลังหมดเวลา 409; กลุ่มละ 1 ครั้ง; approve สร้างคะแนนใน tx เดียว |
| M5 | คะแนน: batch, reverse, adjustment, lock | `/admin/score-batches`, `/admin/scores*`, `/admin/groups/{id}/score-adjustments`, `/admin/settings` | ยกเลิกซ้ำ 409; `expectedTotal` ไม่ตรง 409 `TOTAL_CHANGED`; lock → 423 ทุกทาง |
| M6 | สถานะในค่าย + เช็คชื่อน้อง/staff | `/presence`, `/admin/presence*`, `/admin/checkin*` | ไม่มี note สำหรับ temporarily_out/left_camp → 422; เช็คชื่อสร้าง presence in_camp ใน tx เดียว; ซ้ำในรอบ 409 |
| M7 | Staff: home, schedule, my-group, directory + audit การเข้าดู | `/staff/*`, `/schedule`, `/directory*` | พี่กลุ่มเห็นแค่กลุ่มตัวเอง; เปิดรายละเอียด = เขียน audit 1 แถว |
| M8 | ผลคณะ + ประกาศพร้อมกัน | `/me/faculty-results`, `/admin/faculty-*` | ก่อนเวลา: ไม่มี `results`; หลังเวลา: มี; แก้หลังประกาศเห็นทันที |
| M9 | Admin อื่น ๆ: dashboard, search, groups/mentor/move, users/unlink/regenerate, participants/staff edit, activities หลัก, announcements + LINE push queue, reports (xlsx), view-as, audit, settings, ปิดค่าย + job ลบข้อมูล | `/admin/*` ที่เหลือ | 1 กลุ่ม 1 พี่กลุ่ม (409); ปิดค่ายต้อง confirm ตรงตัว; หลังปิด participant/staff → 403 `CAMP_CLOSED` |
| M10 | ลบของเก่า: `/register`, `/buddy/*`, `/admin/buddy/*`, ตาราง buddy (ถามก่อน) | — | ไม่มี route เก่าค้าง; test เดิมที่เกี่ยวข้องถูกลบ/แก้ |

## 6. วิธีทดสอบที่ต้องมี

- **Unit/handler test** ต่อ endpoint: กรณีสำเร็จ + กรณีสิทธิ์ไม่พอ (อย่างน้อย participant, staff ฝ่ายอื่น, admin) + error code หลักตาม openapi
- **Contract test**: response ของ endpoint ใหม่ต้องตรง schema ใน `openapi.yaml` (ใช้ validator ที่ repo มี หรือเพิ่ม เช่น `kin-openapi`)
- **เวลา**: ใช้ clock ปลอมทดสอบ เปิด/ปิดกิจกรรม, ประกาศผลคณะ, rate limit
- **Transaction**: จำลอง error กลางทางแล้วตรวจว่าไม่มีข้อมูลครึ่ง ๆ กลาง ๆ (เช่น อนุมัติหลักฐานแต่ไม่มีคะแนน)
- ห้ามปิด/ข้าม test เพื่อให้ผ่าน; ถ้า test เดิมขัดกับดีไซน์ใหม่ ให้แก้ test พร้อมอธิบายใน PR

## 7. รูปแบบการส่งงาน

- 1 milestone = 1 branch/PR (ชื่อเช่น `feat/m4-special-activities`), commit ย่อยอ่านเข้าใจได้
- PR description: ทำอะไร, endpoint ที่เพิ่ม/เปลี่ยน, migration ที่เพิ่ม, วิธีทดสอบ, สิ่งที่ยังไม่ได้ทำ/คำถาม
- ถ้าต้องเปลี่ยน openapi ให้แก้ `docs/design/openapi.yaml` ใน PR เดียวกันและบอกทีม frontend
- อัปเดต mock ฝั่ง frontend ไม่ใช่หน้าที่ของ repo นี้ — แค่ระบุใน PR ว่า shape ไหนเปลี่ยน

## 8. Checklist endpoint (ติ๊กเมื่อเสร็จ + มี test)

- [ ] M0 envelope `meta.serverTime` / middleware สิทธิ์ / audit helper
- [ ] `POST /link/preview` · `POST /link/confirm` · `GET /me` (ขยาย)
- [ ] `GET /groups/me` · `GET /groups/me/members/{userId}` · `GET /scoreboard` · `GET /announcements`
- [ ] `GET /me/faculty-results`
- [ ] `GET /special-activities` · `GET /special-activities/{id}` · `POST /special-activities/{id}/submissions`
- [ ] `GET /staff/home` · `GET /schedule` · `GET /staff/my-group/participants`
- [ ] `GET /directory` · `GET /directory/participants/{id}` · `GET /directory/staff/{id}` · `GET /presence`
- [ ] `GET/POST /staff/special-activities` · `PATCH /staff/special-activities/{id}` · `POST .../open` · `POST .../close`
- [ ] `GET /admin/dashboard` · `GET /admin/search`
- [ ] `GET /admin/submissions` · `GET /admin/submissions/{id}` · `POST .../approve|reject|allow-resubmit`
- [ ] `GET/POST /admin/checkin-rounds` · `GET .../current` · `GET .../{id}/missing` · `POST /admin/checkins` · `DELETE /admin/checkins/{id}`
- [ ] `POST /admin/presence` · `GET /admin/presence/{type}/{id}/history`
- [ ] `POST /admin/score-batches` · `GET /admin/scores` · `POST /admin/scores/{id}/reverse` · `POST /admin/groups/{id}/score-adjustments`
- [ ] `GET /admin/faculty-results` · `PUT /admin/faculty-results/{participantId}` · `PUT /admin/faculty-reveal` · `POST /admin/faculty-reveal/now`
- [ ] `GET/POST /admin/activities` · `PATCH/DELETE /admin/activities/{id}`
- [ ] `GET /admin/special-activities` · `PATCH/DELETE /admin/special-activities/{id}` · `POST .../extend`
- [ ] `GET/POST /admin/announcements` · `PATCH /admin/announcements/{id}` · LINE push queue
- [ ] `GET/POST /admin/groups` · `GET/PATCH /admin/groups/{id}` · `PUT .../mentor` · `POST /admin/participants/{id}/move`
- [ ] `GET /admin/imports/template` · `POST /admin/imports/preview` · `POST /admin/imports/{id}/commit`
- [ ] `GET/POST /admin/users` · `PATCH /admin/users/{id}` · `POST .../unlink-line`
- [ ] `GET/PATCH /admin/participants/{id}` · `POST .../regenerate-code` · `GET/PATCH /admin/staff/{id}`
- [ ] `GET /admin/reports/{type}` (json + xlsx, audit export)
- [ ] `POST/DELETE /admin/view-as`
- [ ] `GET /admin/audit`
- [ ] `GET/PATCH /admin/settings` · `POST /admin/camp/close` · job ลบข้อมูลส่วนตัว · job ปิดกิจกรรมหมดเวลา
- [ ] ลบ `/register`, `/buddy/*`, `/admin/buddy/*`

## 9. เรื่องที่ยังไม่ได้ตัดสินใจ — ห้ามเดา ให้ทำแบบตั้งค่าได้หรือถาม

| เรื่อง | ทำไปก่อนแบบนี้ |
|---|---|
| staff ผูก LINE ครั้งแรกด้วยวิธีไหน | ทำ `/link/*` ให้รองรับรหัส `ST-` ด้วย แต่ปิดไว้ด้วย flag จนกว่าจะยืนยัน |
| เช็คชื่อกี่รอบต่อวัน / staff เช็คทุกรอบไหม | รอบสร้างโดย admin (`checkin_rounds`) ไม่ hardcode; ค่าเริ่มต้น `checkin_rounds_per_day = 2` |
| ลบข้อมูลส่วนตัวกี่วันหลังจบค่าย | `personal_data_retention_days` ใน settings ค่าเริ่มต้น 30 |
| พี่กลุ่มเห็นผลคณะของน้องไหม / ซ่อนผลกลับได้ไหม / ส่ง LINE ตอนประกาศไหม | ยังไม่ทำ (participant + admin เท่านั้น) |
| พี่กิจแก้กิจกรรมของคนอื่น / แก้หลังเปิด | อนุญาตเฉพาะเจ้าของ + admin; หลังเปิดแก้ได้แค่ `title/details` |
| ฝ่ายสวัสดิการ/พยาบาลเข้า directory ไหม | ให้สิทธิ์ตาม config รายการฝ่ายที่เข้า directory ได้ (ค่าเริ่มต้น `GROUP`, `ACTIVITY`) |
| ข้อความหน้า 1.6 เรื่องใครเห็นข้อมูลสุขภาพ | ไม่กระทบ backend จนกว่าจะตัดสินใจ |

ถ้าเจอเรื่องอื่นที่ไม่ชัด: เขียนคำถามไว้ใน PR และเลือกทางที่ **ปลอดภัยกว่า** (ให้สิทธิ์น้อยกว่า, ไม่ลบข้อมูล)

## 10. Definition of Done (ทั้งโปรเจกต์)

- ทุก endpoint ใน `openapi.yaml` ทำงานตาม schema และมี test สิทธิ์
- `go build ./...`, `go vet ./...`, test ทั้งหมดผ่าน; lint ตามที่ repo ใช้
- ไม่มี route/ตาราง Buddy และ register ค้าง
- README อัปเดต: env ใหม่ (object storage, LINE Messaging token สำหรับ push, retention), วิธีรัน migration, วิธี import ข้อมูลตัวอย่าง
- มี seed/fixture สำหรับ dev: 6 กลุ่ม, ~20 ลูกค่าย, ~8 staff (มีทุกฝ่าย), 1 admin, กิจกรรมพิเศษทุกสถานะ — ใช้ข้อมูลสมมติเท่านั้น ห้ามใช้ข้อมูลจริงของน้อง
