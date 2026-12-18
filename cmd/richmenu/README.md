# CUCM 26 rich menu publisher

Run from the backend root. This operator command stages images on @944zwqfc.
It never links users, changes the OA default, sends messages or deletes old menus.
The deployed role sync worker controls assignments.

## Artwork

Put exactly one PNG, JPG or JPEG per role in a private directory such as
`.cache/rich-menu`. Use guest (2500 × 843) and participant, staff, mentor,
activity and admin (2500 × 1686). Each image must be at most 1,000,000 bytes.
The button order in layout.json runs left to right, then top to bottom.
Column widths are 833, 834, 833 pixels. Each row is 843 pixels tall.

## Preview and publish

PowerShell, starting with Admin only:

```powershell
$liff = ((Get-Content deploy/.env.github-production | Where-Object { $_ -match '^VITE_LIFF_ID=' }) -split '=')[1]
go run ./cmd/richmenu -liff $liff -dir .cache/rich-menu -roles admin
go run ./cmd/richmenu -liff $liff -dir .cache/rich-menu -roles admin -env-file deploy/backend.env -upload
```

Without -upload, only local checks run. If -env-file is omitted the process
reads LINE_CHANNEL_ACCESS_TOKEN from the environment. Keep secrets out of command
arguments and source control. To stage more roles use -roles participant,staff,mentor,activity.
For -roles all or guest supply -help-url and -contact-url with approved public
HTTPS destinations. The login button opens the LIFF root.

For the temporary CUCM26 layout use the public guide in deploy/Caddyfile
and the team's Instagram. Preview all 33 areas with the following command.
Append `-env-file deploy/backend.env -upload` to stage the images.

```powershell
go run ./cmd/richmenu -liff $liff -dir .cache/rich-menu -roles all -help-url https://chulachiangmaicamp.com/camp-guide -contact-url https://www.instagram.com/chulachiangmai/
```

The command validates with LINE before creating a menu. Its name hashes the
image and action configuration. Repeating an unchanged upload reuses that menu.
Run a single publisher at a time. After an interrupted upload rerun the same command.
Only copy successful LINE_RICH_MENU_* output lines into the server configuration.

## Switch artwork

Replace the image file with the approved design and rerun the publisher.
Record the previous menu ID for rollback. Update only the matching ID on
the server and recreate the backend. See [rollout](../../docs/launch/04a-line-oa.md).
With admin mode, verify all six buttons inside LINE before switching to all.
Check the per-user assignment in LINE as well as the worker state. LINE can
accept a link request for a non-friend without actually assigning the menu.
A signed follow event triggers a refresh after the user adds the OA.
To roll back, restore the previous ID and restart the backend. Off only pauses sync.
