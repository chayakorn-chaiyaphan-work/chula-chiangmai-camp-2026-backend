# 4A. LINE Official Account

Use LINE Official Account Manager for the camp chat and one shared menu. The app uses LINE Login and LIFF. No Messaging API channel, webhook, bot token or automatic friend prompt is required for this flow.

## Prepare now

- [ ] Confirm whether the camp already has an OA. Reuse it or have the camp owner create one in [LINE Official Account Manager](https://manager.line.biz/). Confirm the owner, backup administrator and staff responsible for chat.
- [ ] Set the camp name, profile image, description and support hours. Check existing greetings, automatic replies and menu schedules before making changes.
- [ ] Save the OA add-friend link and QR code. Label it “เพิ่มเพื่อน LINE ค่าย”. Keep it distinct from personal attendance QR codes.
- [ ] Copy the [LIFF URL](https://developers.line.biz/en/docs/liff/opening-liff-app/) from the existing LINE Login channel in [LINE Developers Console](https://developers.line.biz/console/). Match its ID to VITE_LIFF_ID. Use https://liff.line.me/{liffId} with the actual ID substituted.
- [ ] Prepare a greeting with the LIFF URL and support hours. Ask users to avoid sending health details, passwords or verification codes in chat.
- [ ] Design a [default Rich Menu](https://developers.line.biz/en/docs/messaging-api/using-rich-menus/) using the Manager template. Prepare one link action labeled “เข้าระบบค่าย” pointing to the LIFF URL. Let the app choose the role after login. Keep the previous menu and schedule for rollback.

## After production HTTPS is ready

- [ ] Complete [LINE Login checks](04-line.md) at https://chulachiangmaicamp.com/. Verify the LIFF URL with channel testers before public release. Confirm channel publication before inviting general users.
- [ ] In Manager, create the Rich Menu, upload its image, set the link action, menu bar text and display period. Check the timezone and any overlapping menus. Enable the greeting and menu at the agreed launch time.
- [ ] On iOS and Android, test adding the OA by QR, opening the greeting link and tapping the menu from an existing chat. Check a new participant, linked participant, ordinary staff, GROUP, ACTIVITY and admin. Confirm restricted screens stay protected and admin QR scanning works.
- [ ] Record the OA ID, menu schedule, test date, device coverage and owner in the team launch log. Distribute the add-friend QR only after the checks pass. If login fails, restore the previous menu and greeting until fixed.
