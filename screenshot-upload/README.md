# screenshot-upload

Uploads files or a directory to a Cloudflare R2 bucket and prints Markdown
links. Uploads are public to anyone with the URL.

```sh
screenshot-upload FILE...
screenshot-upload DIRECTORY
screenshot-upload --as PROJECT/BRANCH DIRECTORY
```

- Each file gets a random address. Images get an image link.
- A directory keeps its structure. If it has an `index.html`, the command
  prints only the link to it.
- With `--as`, the address stays the same, and a new upload replaces the files
  with the same names. It does not delete files.
- The uploaded copy of a PNG file has no text, EXIF or time metadata. Other
  files keep their metadata.
- The command refuses links, hidden files, and names that look like secrets.
- Limits: 100 MB for a file, 1000 files and 500 MB for a directory.

## Install

From the repository root:

```sh
rake screenshot-upload:install
```

This also links the agent skill in `skill/` into `~/.claude/skills` and
`~/.agents/skills`. `rake screenshot-upload:uninstall` removes the links.

The command needs Ruby and no gems. The secret is in the macOS keychain.

## Configure

1. Make an R2 bucket with a public domain, and an R2 API token that can write
   to that bucket only.
2. Write `~/.config/screenshot-upload/config.json`:

   ```json
   {
     "endpoint": "https://ACCOUNT_ID.r2.cloudflarestorage.com",
     "bucket": "BUCKET",
     "public_url": "https://files.example.com",
     "access_key_id": "ACCESS_KEY_ID"
   }
   ```

3. Save the Secret Access Key in the login keychain. The command asks for it:

   ```sh
   security add-generic-password -s screenshot-upload-r2 -a ACCESS_KEY_ID -w
   ```

`SCREENSHOT_UPLOAD_CONFIG` sets another configuration file.
`SCREENSHOT_UPLOAD_SECRET_ACCESS_KEY` replaces the keychain, for example on
Linux.

## Develop

```sh
rake screenshot-upload:lint screenshot-upload:test
```

The tests use a local server. They do not upload anything to R2.
