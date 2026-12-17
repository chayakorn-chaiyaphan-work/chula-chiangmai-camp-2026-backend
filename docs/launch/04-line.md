# 4. LINE integration

- [ ] Use one LINE Login channel and one LIFF app across all environments. Set LINE_CHANNEL_ID in each backend.env and VITE_LIFF_ID in both GitHub environments. Keep the local LINE_LIFF_ID aligned. Keep databases and JWT secrets isolated.
- [ ] Set the LIFF endpoint to https://chulachiangmaicamp.com/ with openid, profile and Scan QR. Test real login on that origin. The [LIFF SDK](https://developers.line.biz/en/reference/liff/#initialize-liff-app) only guarantees initialization at or below the configured endpoint. Use simulated accounts for local UI checks.
- [ ] Test real iOS and Android LINE sessions, external browser login, refresh, logout and session expiry. Verify cookie persistence across the /api proxy.
- [ ] Test N001 preview, cancel, confirm, repeat claim, expired preview and admin unlink. Confirm no contact or health data appears during preview. Document the remaining identity risk of self-confirmation.
- [ ] Verify approved staff enrollment and department access. A P code is an attendance identifier. It must not grant privileged access by itself.
- [ ] Before release, ensure login-only startup works without Messaging API credentials and disable LINE announcement delivery. No webhook is planned.
- [ ] Complete the [LINE Official Account checklist](04a-line-oa.md). Verify the shared menu opens the correct home for each role.

**Exit** Record device coverage and expected versus actual results. Never include ID tokens, cookies or real contact details.
