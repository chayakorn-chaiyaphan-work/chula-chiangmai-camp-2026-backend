# 4A. LINE Official Account

Use Official Account Manager for the greeting and chat. The API synchronizes [per-user menus](https://developers.line.biz/en/docs/messaging-api/per-user-rich-menus/) using the Messaging API channel under the same provider as LINE Login. Keep the channel access token on the server.

## Prepare now

- [ ] Confirm whether the camp already has an OA. Reuse it or have the camp owner create one in [LINE Official Account Manager](https://manager.line.biz/). Confirm the owner, backup administrator and staff responsible for chat.
- [ ] Set the camp name, profile image, description and support hours. Check existing greetings, automatic replies and menu schedules before making changes.
- [ ] Save the OA add-friend link and QR code. Label it “เพิ่มเพื่อน LINE ค่าย”. Keep it distinct from personal attendance QR codes.
- [ ] Copy the [LIFF URL](https://developers.line.biz/en/docs/liff/opening-liff-app/) from the existing LINE Login channel in [LINE Developers Console](https://developers.line.biz/console/). Match its ID to VITE_LIFF_ID. Use https://liff.line.me/{liffId} with the actual ID substituted.
- [ ] Prepare a greeting with the LIFF URL and support hours. Ask users to avoid sending health details, passwords or verification codes in chat.
- [ ] Prepare guest artwork (2500 × 843) and five role images (2500 × 1686), with three columns per row. Record previous default and individual assignments before switching.

## Backend rollout

Apply migration 000019. Create the menus and upload artwork via the Messaging API before configuring their IDs in the backend environment. Check each LIFF action against the approved artwork. Never use preview identities for this step.

| LINE_RICH_MENU_MODE | Behavior |
| --- | --- |
| off or unset | No synchronization. Existing LINE assignments remain. |
| admin | Requires LINE_RICH_MENU_ADMIN. Targets every active admin and revokes obsolete pilot assignments. Leaves the OA default untouched. |
| all | Requires all six distinct IDs in deploy/backend.env.example. Sets the OA default to Guest and synchronizes existing and new users. |

Restart the backend when changing mode or IDs. Test admin first. Check the number of active admins before enabling the pilot. Verify that guest and staff chats remain unchanged. Use all only after the pilot and all six menus are ready.

The worker checks committed account data every 15 seconds and retries failed changes after one minute. Unlinked, suspended and inactive accounts fall back to Guest. A closed camp keeps admin access. Configure the Messaging API channel secret and signed follow webhook at `/api/line/webhook` to refresh existing assignments on follow or unblock. The login channel secret is separate.

For rollback, stop synchronization with off, then restore the saved assignments and default through LINE. Before re-enabling after manual changes, invalidate cached assignments with `UPDATE line_rich_menu_state SET applied=NULL, revision=revision+1, retry_at=now()` while the worker is stopped. Keep the state table until previous personal assignments have been removed.

## After production HTTPS is ready

- [ ] Complete [LINE Login checks](04-line.md) at https://chulachiangmaicamp.com/. Verify the LIFF URL with channel testers before public release. Confirm channel publication before inviting general users.
- [ ] Check for overlapping Manager schedules and enable the greeting and role menus at the agreed launch time.
- [ ] On iOS and Android, test adding the OA by QR, opening the greeting link and tapping the menu from an existing chat. Check a new participant, linked participant, ordinary staff, GROUP, ACTIVITY and admin. Confirm restricted screens stay protected and admin QR scanning works.
- [ ] Record the OA ID, menu schedule, test date, device coverage and owner in the team launch log. Distribute the add-friend QR only after the checks pass. If login fails, restore the previous menu and greeting until fixed.
