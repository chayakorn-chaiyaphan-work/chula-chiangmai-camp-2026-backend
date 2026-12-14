# Backend Handoff — CUCM 26

เอกสารนี้สรุปสิ่งที่ backend (Go Fiber, repo คู่กับ `chula-chiangmai-camp-2026-frontend`) ต้องทำให้รองรับดีไซน์ใหม่

- **สัญญา API ฉบับเต็ม:** `openapi.yaml` (ไฟล์คู่กัน) — เอกสารนี้อธิบายกฎและเหตุผล
- **Figma:** https://www.figma.com/design/85V7Ra2mQ2BDjmvlebkceN/Chula-Chiangmai — หน้า "v2 · แยกตาม Role"
- **ฝั่งหน้าเว็บ:** `FRONTEND_HANDOFF.md`
- ตัวอย่างตารางเขียนแบบ PostgreSQL ปรับตาม DB ที่ใช้จริงได้

---

## 1. หลักการที่ต้องยึด

1. **บังคับสิทธิ์ที่ backend ทุก endpoint** — หน้าเว็บซ่อนปุ่มเพื่อความสะดวกเท่านั้น ตรวจ `role` + ฝ่าย (`department`) + ความเป็นเจ้าของ (กลุ่มตัวเอง / ข้อมูลตัวเอง) จาก session ทุกครั้ง
2. **เวลาเซิร์ฟเวอร์เป็นตัวตัดสิน** — เวลาเปิด/ปิดกิจกรรม, ส่งหลักฐาน, ประกาศผลคณะ, timestamp ทุกอย่าง ใช้ `now()` ของ server ไม่รับเวลาจาก client; ทุก response แนบ `meta.serverTime`
3. **ข้อมูลที่ยังไม่ถึงเวลา/ยังไม่เปิด ห้ามส่งออกไป** — ฉบับร่างกิจกรรมพิเศษ, ผลคณะก่อนประกาศ, อันดับตอนซ่อน — กรองที่ query ไม่ใช่ให้หน้าเว็บซ่อน
4. **Append-only สำหรับประวัติ** — คะแนน (ยกเลิก = สร้างรายการกลับ), สถานะในค่าย, เช็คชื่อ, audit log
5. **PDPA** — ข้อมูลสุขภาพ เบอร์ ผู้ติดต่อฉุกเฉิน ให้เห็นเฉพาะคนที่จำเป็น บันทึกทุกครั้งที่เปิดดูหน้ารายละเอียดและทุกการส่งออก ลบตามกำหนดหลังจบค่าย
6. **Envelope เดิม** — สำเร็จ `{ "data": ..., "meta": { "serverTime": "..." } }`, ผิดพลาด `{ "error": { "code", "message", "requestId", "details" } }` (frontend `client.ts` ใช้รูปแบบนี้อยู่แล้ว เพิ่มแค่ `meta`)
7. **Session เดิม** — `POST /auth/line` ตรวจ ID token กับ LINE แล้วตั้ง cookie `camp_session` (HttpOnly) — ไม่เปลี่ยน

## 2. Role และฝ่าย

| ใครในค่าย | `users.role` | ฝ่าย (`staff_departments`) | สรุปสิทธิ์ |
|---|---|---|---|
| ลูกค่าย | `participant` | — | ข้อมูลตัวเอง, กลุ่มตัวเอง (ข้อมูลทั่วไปของเพื่อน + พี่กลุ่ม), กิจกรรมพิเศษที่เปิดแล้ว, ส่งหลักฐานแทนกลุ่ม, อันดับ, ประกาศ, ผลคณะของตัวเองหลังประกาศ |
| พี่กลุ่ม | `staff` | `GROUP` (+ `groupId` ที่ดูแล) | ตาราง, น้องในกลุ่มตัวเอง (ข้อมูลเต็ม อ่านอย่างเดียว), รายชื่อรวม + รายละเอียด (อ่านอย่างเดียว), สถานะในค่าย (อ่านอย่างเดียว) |
| พี่กิจกรรม | `staff` | `ACTIVITY` | เหมือนพี่กลุ่ม (ยกเว้นน้องในกลุ่ม) + สร้าง/แก้/เปิด/ปิดกิจกรรมพิเศษ — **ไม่มีสิทธิ์ให้คะแนน** |
| พี่ฝ่ายอื่น | `staff` | `WELFARE`, `NURSE`, `ACADEMIC`, ... | สถานะในค่าย (รายชื่อรวม: รอยืนยัน) |
| Admin | `admin` | (อาจมีฝ่ายด้วย) | ทุกอย่างของทุก role + จัดการทั้งหมด |

- staff คนเดียวอยู่ได้หลายฝ่าย → สิทธิ์รวมกัน
- **ปุ่มฉุกเฉินมีเฉพาะลูกค่าย** (ไม่ต้องมี endpoint พิเศษ ใช้เบอร์พี่กลุ่มจาก `/groups/me`)
- 1 กลุ่มมีพี่กลุ่ม **1 คน** (unique)

### ตารางสิทธิ์ย่อ (✅ ได้, 👁 อ่านอย่างเดียว, — ไม่ได้)

| ทรัพยากร | ลูกค่าย | พี่กลุ่ม | พี่กิจกรรม | Admin |
|---|---|---|---|---|
| ผลคณะของตัวเอง | 👁 หลังประกาศ | — | — | ✅ ทุกคน |
| ตารางกิจกรรมหลัก | — | 👁 | 👁 | ✅ |
| กิจกรรมพิเศษ | 👁 open/closed | 👁 | ✅ (รวม draft) | ✅ |
| ส่งหลักฐาน | ✅ กลุ่มละ 1 ครั้ง | — | — | — |
| ตรวจหลักฐาน / ให้ หัก ยกเลิกคะแนน | — | — | — | ✅ |
| ข้อมูลเต็มของน้อง | ตัวเอง | 👁 กลุ่มตัวเอง | — | ✅ |
| รายชื่อรวม + รายละเอียด (เบอร์, ผู้ติดต่อฉุกเฉิน, สุขภาพ) | — | 👁 | 👁 | ✅ |
| สถานะในค่าย | — | 👁 | 👁 | ✅ แก้ได้ |
| เช็คชื่อ (น้อง + staff) | — | — | — | ✅ |
| รหัสประจำตัวน้อง | ของตัวเอง | — | — | ✅ |

## 3. โมเดลข้อมูล

> ตารางที่มีอยู่แล้ว (`users`, `participants`, `staff_roles`, `departments`, `groups`, `group_members`, `activities`, `announcements`, `score_events`) ให้ **ขยาย**; ตาราง buddy **ลบ**

```sql
-- ลูกค่าย: ข้อมูลนำเข้าจาก Excel (ไม่มีการลงทะเบียนเองแล้ว)
ALTER TABLE participants
  ADD COLUMN camper_code        text UNIQUE NOT NULL,   -- เช่น CC-7K4Q2 (ดูข้อ 4.1)
  ADD COLUMN line_linked_at     timestamptz,            -- user_id เป็น NULL ได้จนกว่าจะผูก
  ADD COLUMN school             text,
  ADD COLUMN grade              text,                   -- ม.5, ม.6
  ADD COLUMN religion           text,
  ADD COLUMN diet_type          text,                   -- none | halal | vegetarian | jay
  ADD COLUMN food_allergies     text,
  ADD COLUMN medical_conditions text,
  ADD COLUMN drug_allergies     text,
  ADD COLUMN data_purged_at     timestamptz;
-- ลบ/เลิกใช้: registration_status, faculty/academic_year (เป็นของ staff), medical_notes → แยกเป็น 3 ช่องด้านบน

CREATE TABLE staff_profiles (          -- ข้อมูล staff นำเข้าจาก Excel
  user_id uuid PRIMARY KEY REFERENCES users(id),
  staff_code text UNIQUE NOT NULL,      -- เช่น ST-8M2KD ใช้เช็คชื่อ staff (QR ในหน้า "ฉัน")
  first_name text, last_name text, nickname text,
  faculty text, academic_year int, phone text,
  emergency_contact_name text, emergency_contact_phone text,
  religion text, diet_type text, food_allergies text, medical_conditions text, drug_allergies text,
  data_purged_at timestamptz
);
-- staff_roles: 1 แถวต่อ (user, department); เพิ่ม group_id สำหรับ GROUP
-- groups: เพิ่ม mentor_user_id uuid UNIQUE (1 กลุ่ม 1 พี่กลุ่ม)
-- users: เพิ่ม suspended_at timestamptz

CREATE TABLE link_attempts (id bigserial PRIMARY KEY, line_sub text, ip inet, code_tried text, ok bool, created_at timestamptz DEFAULT now());

-- กิจกรรมหลัก (ขยาย activities เดิม)
ALTER TABLE activities ADD COLUMN camp_day int, ADD COLUMN responsible_departments text[], ADD COLUMN staff_notes text;
-- status เดิม draft|published|cancelled คงไว้; ลูกค่ายไม่เห็นกิจกรรมหลักเลย

CREATE TABLE special_activities (
  id uuid PRIMARY KEY, title text NOT NULL, details text, points int NOT NULL CHECK (points > 0),
  duration_minutes int NOT NULL CHECK (duration_minutes > 0),
  evidence_types text[] NOT NULL,              -- {'IMAGE','TEXT'} (ไม่มี VIDEO)
  status text NOT NULL DEFAULT 'draft',        -- draft | open | closed
  opened_at timestamptz, closes_at timestamptz, closed_at timestamptz,
  created_by uuid REFERENCES users(id), created_at timestamptz, updated_at timestamptz, deleted_at timestamptz
);

CREATE TABLE submissions (
  id uuid PRIMARY KEY, special_activity_id uuid REFERENCES special_activities(id), group_id uuid REFERENCES groups(id),
  submitted_by uuid REFERENCES users(id), text_answer text,
  status text NOT NULL DEFAULT 'pending',      -- pending | approved | rejected
  reviewed_by uuid, reviewed_at timestamptz, reject_reason text,
  resubmit_allowed bool NOT NULL DEFAULT false, score_event_id uuid,
  created_at timestamptz DEFAULT now()
);
CREATE UNIQUE INDEX one_active_submission ON submissions(special_activity_id, group_id) WHERE status <> 'rejected';
CREATE TABLE submission_files (id uuid PRIMARY KEY, submission_id uuid REFERENCES submissions(id), storage_key text, mime text, bytes int);

-- คะแนน (ขยาย score_events เดิม; reversal_of มีอยู่แล้ว)
ALTER TABLE score_events ADD COLUMN batch_id uuid, ADD COLUMN source text DEFAULT 'manual'; -- manual | submission | reversal | adjustment

-- สถานะในค่าย (append-only)
CREATE TABLE presence_events (
  id bigserial PRIMARY KEY, subject_type text NOT NULL,  -- participant | staff
  subject_id uuid NOT NULL, status text NOT NULL, -- not_arrived | in_camp | temporarily_out | left_camp
  note text, source text NOT NULL,               -- admin | checkin
  created_by uuid, created_at timestamptz DEFAULT now(),
  CHECK (status NOT IN ('temporarily_out','left_camp') OR coalesce(note,'') <> '')
);
-- สถานะปัจจุบัน = แถวล่าสุดต่อ subject (view หรือ materialized ตาราง presence_current)

-- เช็คชื่อ
CREATE TABLE checkin_rounds (id uuid PRIMARY KEY, camp_day int, label text, starts_at timestamptz, created_by uuid);
CREATE TABLE checkins (id uuid PRIMARY KEY, round_id uuid REFERENCES checkin_rounds(id),
  subject_type text NOT NULL,           -- participant | staff (เช็คชื่อทั้งน้องและ staff)
  subject_id uuid NOT NULL, checked_by uuid,
  created_at timestamptz DEFAULT now(), cancelled_at timestamptz, cancelled_by uuid);
CREATE UNIQUE INDEX one_checkin ON checkins(round_id, subject_type, subject_id) WHERE cancelled_at IS NULL;

-- ผลคณะ
CREATE TABLE faculty_results (participant_id uuid PRIMARY KEY, faculty_1 text, faculty_2 text, faculty_3 text,
  updated_by uuid, updated_at timestamptz);

-- ประกาศ (ขยาย)
ALTER TABLE announcements ADD COLUMN status text DEFAULT 'published', -- draft | published
  ADD COLUMN pinned bool DEFAULT false, ADD COLUMN send_line bool DEFAULT true,
  ADD COLUMN audience_group_ids uuid[], ADD COLUMN audience_departments text[];
-- audience: all | participants | staff | groups | departments

-- ตั้งค่าค่าย (แถวเดียว)
CREATE TABLE camp_settings (
  id int PRIMARY KEY DEFAULT 1 CHECK (id = 1),
  camp_name text, starts_on date, ends_on date, emergency_phone text,
  checkin_rounds_per_day int DEFAULT 2,
  scoreboard_visible bool DEFAULT true, scores_locked bool DEFAULT false,
  faculty_reveal_at timestamptz,                  -- เวลาประกาศผลคณะพร้อมกันทุกคน
  feature_special_activities bool DEFAULT true, feature_emergency_button bool DEFAULT true,
  feature_friend_profiles bool DEFAULT true,
  personal_data_retention_days int DEFAULT 30,
  closed_at timestamptz
);

CREATE TABLE audit_logs (            -- append-only: ห้าม UPDATE/DELETE (revoke สิทธิ์ที่ DB)
  id bigserial PRIMARY KEY, actor_id uuid, actor_role text, impersonating_user_id uuid,
  kind text NOT NULL,                 -- view | change | export | auth
  action text NOT NULL,               -- เช่น participant.view_detail, score.reverse, user.unlink_line
  target_type text, target_id text, category text, -- health | contact | ...
  detail jsonb, ip inet, created_at timestamptz DEFAULT now()
);

CREATE TABLE imports (id uuid PRIMARY KEY, type text, -- participants | staff | faculty_results
  filename text, uploaded_by uuid, preview jsonb, status text, -- previewed | committed | expired
  created_at timestamptz, committed_at timestamptz);
```

## 4. กฎธุรกิจแต่ละเรื่อง

### 4.1 รหัสประจำตัว + ผูก LINE
- รหัส staff ใช้รูปแบบเดียวกันแต่ขึ้นต้น `ST-` (สร้างตอนนำเข้า/เพิ่ม staff) ใช้เช็คชื่อ staff
- รูปแบบ `CC-` + 5 ตัวจาก `ABCDEFGHJKMNPQRSTUVWXYZ23456789` (ไม่มี O/0/I/1/L) สุ่มด้วย CSPRNG, unique
- `POST /link/preview {code}` → คืน `{ displayName, nickname, school, groupName, maskedCode }` **ไม่คืนข้อมูลอ่อนไหว**
- `POST /link/confirm {code}` → ผูก `participants.user_id = session.user` ถ้ายังไม่ถูกผูก; ถ้าผูกแล้วกับคนอื่น → `409 CODE_ALREADY_LINKED`
- จำกัดการลองผิด: เช่น 5 ครั้ง / 15 นาที ต่อ LINE account และต่อ IP → `429 TOO_MANY_ATTEMPTS` + `retryAfterSeconds`; บันทึกใน `link_attempts`
- staff: ผูกตามที่ admin เพิ่มไว้ (รอยืนยันวิธี เช่น admin ส่งรหัสเชิญ หรือจับคู่จาก LINE ที่ admin เลือก)
- admin `regenerate-code` → รหัสเดิมใช้ไม่ได้ทันที; `unlink-line` → ปลด `user_id`

### 4.2 กิจกรรมพิเศษ
- สร้างโดยฝ่าย `ACTIVITY` หรือ admin; `status = draft` เริ่มต้น
- `POST /open`: `opened_at = now()`, `closes_at = opened_at + duration_minutes`, `status = open` (**นับตอนเปิด ไม่ใช่ตอนสร้าง**)
- ปิดอัตโนมัติ: ถือว่าปิดเมื่อ `now() >= closes_at` (คำนวณตอน query หรือ job ทุกนาทีตั้ง `status = closed`)
- `POST /close`: ปิดก่อนเวลา; `POST /extend {minutes}` (admin): เลื่อน `closes_at`
- ลูกค่ายเห็นเฉพาะ `open` และ `closed` (ไม่เคยเห็น `draft`) — **กรองใน query**
- แก้ `points/duration` หลังเปิดแล้ว: รอยืนยัน (แนะนำให้แก้ได้เฉพาะ admin)

### 4.3 ส่งหลักฐาน + ตรวจ
- ลูกค่ายคนไหนในกลุ่มก็ส่งแทนกลุ่มได้ — **กลุ่มละ 1 ครั้งต่อกิจกรรม** (unique index ข้อ 3) ยกเว้นถูก reject แล้ว admin `allow-resubmit`
- ตรวจ `now() < closes_at` ที่ server → ไม่ทัน `409 ACTIVITY_CLOSED`
- ไฟล์: รูปภาพเท่านั้น (jpeg/png/heic/webp), จำกัดขนาด/จำนวน, เก็บใน object storage แบบ private, เสิร์ฟผ่าน signed URL อายุสั้น
- `approve` → สร้าง `score_events(points = activity.points, source='submission')` ใน transaction เดียว; `reject {reason}` บังคับเหตุผล

### 4.4 คะแนนกลุ่ม (admin เท่านั้น)
- `POST /admin/score-batches { activityId?, reason?, entries: [{ groupId, points }] }` — `points` เป็นจำนวนเต็ม ≠ 0 (ลบ = หัก) บันทึกทุก entry ใน transaction เดียวด้วย `batch_id`
- ยกเลิก = `POST /admin/scores/{id}/reverse` สร้างรายการ `-points` ที่ `reversal_of = id` (ห้ามยกเลิกซ้ำ)
- **ปรับคะแนนโดยตรง (แก้คะแนนที่ให้ผิด):** `POST /admin/groups/{id}/score-adjustments { newTotal | delta, reason, expectedTotal }` — ไม่ผูกกิจกรรม, `reason` บังคับ; server คำนวณ `delta = newTotal - currentTotal` ใน transaction (lock แถวกลุ่ม) ถ้า `expectedTotal` ไม่ตรงกับยอดปัจจุบัน → `409 TOTAL_CHANGED`; `delta = 0` → `422`; บันทึกเป็น `score_events(source='adjustment')` 1 แถว (ไม่แก้/ลบรายการเดิม) + audit
- `scores_locked = true` → ปฏิเสธทุกการเพิ่ม/หัก/ยกเลิก/อนุมัติหลักฐาน `423 SCORES_LOCKED`
- `scoreboard_visible = false` → `GET /scoreboard` สำหรับ participant คืน `{ visible: false, entries: [] }` (staff/admin ยังเห็น)

### 4.5 สถานะในค่าย
- `GET /presence?type=participant|staff&groupId&department&status&q` → `{ summary: {in_camp, temporarily_out, left_camp, not_arrived}, items: [...] }` ทุก staff/admin
- `POST /admin/presence` เฉพาะ admin; `temporarily_out`/`left_camp` ต้องมี `note` → `422 NOTE_REQUIRED`
- เช็คชื่อสำเร็จ (ทั้งน้องและ staff) → เพิ่ม `presence_events(status='in_camp', source='checkin')` อัตโนมัติ
- เริ่มต้นลูกค่าย = `not_arrived`; staff ไม่มีสถานะนี้

### 4.6 เช็คชื่อ (ลูกค่าย **และ staff**)
- เช็คชื่อทั้งน้องและ staff ในรอบเดียวกัน (หน้า 4.4 สลับ ลูกค่าย | Staff)
- `POST /admin/checkins { code | participantId | staffId, roundId? }` — รหัส `CC-` = น้อง, `ST-` = staff; ไม่ส่ง `roundId` = รอบปัจจุบัน; ซ้ำ → `409 ALREADY_CHECKED_IN` (คืนเวลาเดิม)
- `DELETE /admin/checkins/{id}` = ยกเลิก (soft, บันทึกคนยกเลิก)
- `GET /admin/checkin-rounds/{id}/missing?type=participant|staff&groupId&department` → ใครยังไม่เช็ค (dashboard แสดงทั้งน้องและ staff)
- รอบเช็คชื่อมีตัวเลขแยก `participants {checkedIn,total}` และ `staff {checkedIn,total}`

### 4.7 ผลคณะ (ประกาศพร้อมกันทุกคน)
- ไม่มีการอนุมัติรายคน; admin นำเข้า/แก้ได้ทุกเมื่อ
- `camp_settings.faculty_reveal_at` = เวลาประกาศ; `POST /admin/faculty-reveal/now` ตั้งเป็น `now()`
- `GET /me/faculty-results` (participant):
  - `now() < faculty_reveal_at` หรือไม่ได้ตั้ง → `{ status: "pending", revealAt }` **ไม่มี results**
  - ถึงเวลาแล้ว → `{ status: "revealed", revealedAt, results: { faculty1, faculty2, faculty3 } | null }`
- แก้หลังประกาศ → น้องเห็นค่าใหม่ทันที; บันทึก audit ทุกครั้ง
- ก่อนประกาศ dashboard ควรเตือนจำนวนน้องที่ยังไม่มีผล (`GET /admin/faculty-results` คืน `summary.missing`)

### 4.8 รายชื่อ + การเข้าดูข้อมูล
- `GET /directory` (staff/admin): รายการ **ไม่มีเบอร์/ผู้ติดต่อฉุกเฉิน/รหัส** มีแค่ ชื่อ, ชื่อเล่น, กลุ่ม/ฝ่าย, tags (`halal`, `vegetarian`, `seafood_allergy`, `nut_allergy`, `food_allergy`, `medical_condition`, `drug_allergy`) + `mealSummary` ตอน `type=all`
- `GET /directory/participants/{id}` และ `/directory/staff/{id}` → ข้อมูลเต็ม + **เขียน `audit_logs(kind='view')` ทุกครั้ง**
- พี่กลุ่ม: `GET /staff/my-group/participants` เฉพาะกลุ่มที่ตัวเองดูแล

### 4.9 ประกาศ + LINE
- `POST /admin/announcements` รองรับ `status: draft|published`, `pinned`, `sendLine`, audience ตามตาราง
- ส่ง LINE push แบบ async (queue) → อัปเดต `deliveryStatus` และ `recipientCount`; ล้มเหลวเก็บ `deliveryError`
- ลูกค่ายเห็นเฉพาะประกาศที่ audience ครอบคลุมตัวเอง

### 4.10 นำเข้า Excel
- `POST /admin/imports/preview` (multipart `file`, `type`) → ตรวจทุกแถว คืน `{ importId, total, toCreate, toUpdate, errors: [{ row, field, message }] }` **ยังไม่เขียนข้อมูลจริง**
- `POST /admin/imports/{id}/commit { generateCodes: true }` → เขียนเฉพาะแถวที่ผ่าน ใน transaction
- จับคู่แถวเดิมด้วยรหัสประจำตัว (ถ้ามี) หรือ ชื่อ+นามสกุล+โรงเรียน
- แม่แบบ: `GET /admin/imports/template?type=participants|staff|faculty_results`

### 4.11 ดูในมุมมองของ role (impersonation แบบอ่านอย่างเดียว)
- `POST /admin/view-as { userId }` → session ได้ `impersonating_user_id`; ทุก `GET` ทำงานเหมือนเป็น user นั้น
- **ทุก method ที่ไม่ใช่ GET → `403 READ_ONLY_IMPERSONATION`**; ทุก request บันทึก audit พร้อม `impersonating_user_id`
- `DELETE /admin/view-as` ออก; หมดอายุเอง (เช่น 30 นาที)

### 4.12 ปิดค่าย + ลบข้อมูลส่วนตัว
- `POST /admin/camp/close { confirm: "ปิดค่าย26" }` → `closed_at = now()`; หลังปิด: participant/staff เข้าไม่ได้ (`403 CAMP_CLOSED`), admin ยังเข้าได้
- Job รายวัน: ถ้า `now() >= closed_at + personal_data_retention_days` → ล้าง `phone`, ผู้ติดต่อฉุกเฉิน, ข้อมูลสุขภาพ/อาหาร ของ participants + staff_profiles, ลบไฟล์หลักฐาน, ตั้ง `data_purged_at`

## 5. รายการ endpoint (สรุป — รายละเอียดใน `openapi.yaml`)

| กลุ่ม | Method & Path | ใครเรียกได้ |
|---|---|---|
| Auth | `POST /auth/line`, `POST /auth/logout` | ทุกคน |
| | `GET /me` (ขยาย: `linked`, `staff.departments`, `staff.groupId`, `staff.staffCode`, `camperCode` เฉพาะลูกค่าย) | ทุกคน |
| | `POST /link/preview`, `POST /link/confirm` | participant ที่ยังไม่ผูก |
| ลูกค่าย | `GET /me/faculty-results` | participant |
| | `GET /groups/me`, `GET /groups/me/members/{userId}` | participant |
| | `GET /special-activities`, `GET /special-activities/{id}` | participant (open/closed), staff, admin |
| | `POST /special-activities/{id}/submissions` (multipart) | participant |
| | `GET /scoreboard`, `GET /announcements` | ทุกคน |
| Staff | `GET /staff/home`, `GET /schedule` | staff, admin |
| | `GET /staff/my-group/participants` | staff (GROUP) |
| | `GET /directory`, `GET /directory/participants/{id}`, `GET /directory/staff/{id}` | staff, admin |
| | `GET /presence` | staff, admin |
| | `GET/POST /staff/special-activities`, `PATCH /staff/special-activities/{id}`, `POST .../{id}/open`, `POST .../{id}/close` | staff (ACTIVITY), admin |
| Admin | `GET /admin/dashboard`, `GET /admin/search` | admin |
| | `GET /admin/submissions`, `GET /admin/submissions/{id}`, `POST .../approve`, `.../reject`, `.../allow-resubmit` | admin |
| | `GET/POST /admin/checkin-rounds`, `GET /admin/checkin-rounds/current`, `GET .../{id}/missing`, `POST /admin/checkins`, `DELETE /admin/checkins/{id}` | admin |
| | `POST /admin/presence`, `GET /admin/presence/{type}/{id}/history` | admin |
| | `POST /admin/score-batches`, `GET /admin/scores`, `POST /admin/scores/{id}/reverse`, `POST /admin/groups/{id}/score-adjustments` | admin |
| | `GET /admin/faculty-results`, `PUT /admin/faculty-results/{participantId}`, `PUT /admin/faculty-reveal`, `POST /admin/faculty-reveal/now` | admin |
| | `GET/POST /admin/activities`, `PATCH/DELETE /admin/activities/{id}` | admin |
| | `GET /admin/special-activities`, `PATCH/DELETE /admin/special-activities/{id}`, `POST .../{id}/extend` | admin |
| | `GET/POST /admin/announcements`, `PATCH /admin/announcements/{id}` | admin |
| | `GET/POST /admin/groups`, `GET/PATCH /admin/groups/{id}`, `PUT /admin/groups/{id}/mentor`, `POST /admin/participants/{id}/move` | admin |
| | `GET /admin/imports/template`, `POST /admin/imports/preview`, `POST /admin/imports/{id}/commit` | admin |
| | `GET/POST /admin/users`, `PATCH /admin/users/{id}`, `POST /admin/users/{id}/unlink-line` | admin |
| | `GET/PATCH /admin/participants/{id}`, `POST /admin/participants/{id}/regenerate-code`, `GET/PATCH /admin/staff/{id}` | admin |
| | `GET /admin/reports/{type}` (`meals`, `medical`, `scores`, `roster`, `checkins`) | admin |
| | `POST/DELETE /admin/view-as` | admin |
| | `GET /admin/audit` | admin |
| | `GET/PATCH /admin/settings`, `POST /admin/camp/close` | admin |

## 6. เทียบกับ API ปัจจุบัน

| ปัจจุบัน | ทำอะไร |
|---|---|
| `POST /register` | **ลบ** (แทนด้วย import + `/link/*`) |
| `GET /buddy/me`, `/admin/buddy/*` + ตาราง buddy | **ลบ** |
| `GET /activities` | ลูกค่าย**เลิกใช้** → ย้ายเป็น `GET /schedule` (staff/admin) |
| `GET /me` | **ขยาย** field (ดู `Me` ใน openapi) |
| `GET /groups/me` | **ขยาย**: พี่กลุ่ม 1 คนพร้อมเบอร์, เพื่อนเฉพาะข้อมูลทั่วไป |
| `GET /scoreboard` | **เปลี่ยน shape** เป็น `{ visible, entries }` |
| `POST /admin/scores` | คงไว้ได้ แต่หน้าเว็บใหม่ใช้ `POST /admin/score-batches` และ `/reverse` |
| `GET /admin/scores` | คงไว้ + filter (`groupId`, `kind=add\|deduct\|reversed`) |
| `/admin/groups`, `/admin/groups/assign` | คงไว้ + เพิ่ม mentor/move |
| `/admin/activities` | คงไว้ + `DELETE` + field ใหม่ |
| `/admin/announcements` | คงไว้ + field ใหม่ + `PATCH` |
| `/admin/users` | คงไว้ + `POST`, `PATCH`, unlink |

## 7. Error codes ที่หน้าเว็บจะแปลเป็นข้อความไทย

`UNAUTHENTICATED` 401 · `FORBIDDEN` 403 · `READ_ONLY_IMPERSONATION` 403 · `CAMP_CLOSED` 403 · `NOT_FOUND` 404 · `CODE_NOT_FOUND` 404 · `CODE_ALREADY_LINKED` 409 · `ALREADY_LINKED` 409 · `ACTIVITY_CLOSED` 409 · `ACTIVITY_NOT_OPEN` 409 · `ALREADY_SUBMITTED` 409 · `ALREADY_CHECKED_IN` 409 · `ALREADY_REVERSED` 409 · `TOTAL_CHANGED` 409 · `VALIDATION_FAILED` 422 (+ `details`) · `NOTE_REQUIRED` 422 · `SCORES_LOCKED` 423 · `TOO_MANY_ATTEMPTS` 429 (+ `retryAfterSeconds` ใน `details`)

## 8. สถาปัตยกรรม: Monolith (ไม่ใช่ microservice)

ระบบนี้ทำเป็น **monolith ตัวเดียว** (Go Fiber 1 binary + ฐานข้อมูล 1 ตัว + object storage สำหรับรูปหลักฐาน) — ไม่แยก service

ผลที่ตามมา:
- ทุกอย่างที่ต้องสอดคล้องกันทำใน **transaction เดียวของ DB** ได้เลย เช่น อนุมัติหลักฐาน + สร้างคะแนน, เช็คชื่อ + ตั้งสถานะ in_camp, ปรับคะแนน + audit log
- ตรวจสิทธิ์ที่ **middleware กลาง** (อ่าน session → role, ฝ่าย, กลุ่มที่ดูแล, impersonation) แล้วแต่ละ handler ตรวจความเป็นเจ้าของเพิ่ม
- audit log เขียนจาก helper กลางใน transaction เดียวกับการเปลี่ยนแปลง (ไม่ต้องมี event bus)
- งานเบื้องหลังรันใน process เดียวกัน (goroutine/scheduler): ปิดกิจกรรมพิเศษที่หมดเวลา, ส่ง LINE push จากตาราง queue ใน DB, ลบข้อมูลส่วนตัวหลังปิดค่าย — ถ้ารันหลาย instance ให้ใช้ DB lock (เช่น `pg_try_advisory_lock`) กันงานซ้ำ
- deploy ชิ้นเดียว; frontend เรียก `/api/*` ตัวเดียวเหมือนเดิม

แนะนำแบ่ง **package ภายใน** ให้โค้ดอ่านง่าย (ไม่ใช่ service แยก):

| Package | ดูแล |
|---|---|
| `auth` | LINE login, session, `/me`, link รหัส, impersonation (view-as), middleware สิทธิ์ |
| `roster` | participants, staff, groups, directory, import Excel, รหัส `CC-`/`ST-`, faculty results |
| `ops` | presence, check-in (น้อง + staff), dashboard |
| `activity` | schedule, special activities, submissions, ไฟล์หลักฐาน |
| `scoring` | score events, batches, adjustments, scoreboard |
| `comms` | announcements, LINE push queue |
| `audit` | helper เขียน audit log + endpoint อ่าน log |
| `settings` | camp settings, feature flags, ปิดค่าย + job ลบข้อมูล |

## 9. ยังรอยืนยัน

- staff ยืนยันตัวตนครั้งแรกด้วยวิธีไหน / น้องได้รับรหัสประจำตัวทางไหน
- เช็คชื่อกี่รอบต่อวัน / ลบข้อมูลส่วนตัวกี่วันหลังจบค่าย (ตอนนี้ตั้งค่าเริ่มต้น 2 รอบ, 30 วัน)
- ผลคณะ: มีรายละเอียดเพิ่มไหม / พี่กลุ่มเห็นผลน้องไหม / ซ่อนกลับได้ไหม / ส่ง LINE ตอนประกาศไหม
- กิจกรรมพิเศษ: แก้หลังเปิดได้ไหม / ปิดรับตามเวลาที่กำหนดด้วยไหม / พี่กิจแก้ของคนอื่นได้ไหม
- ฝ่ายสวัสดิการ/พยาบาลเข้าถึงรายชื่อรวมไหม
- เพดานคะแนนต่อกิจกรรม
