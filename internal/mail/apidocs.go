package mail

// APIDocs is the Email chapter of the API reference. A section sign stands for a
// backtick and {{base}} is this server's /v1 address, as in the reference itself
// (internal/gateway).
const APIDocs = `## Email

Mailboxes the key's owner connected under Email. A key reaches only the
mailboxes its settings allow, each with its own permissions: §read§ (list,
search, read, attachments), §send§ (send, reply), §organize§ (mark, move,
drafts) and §delete§. A key starts with no email access.

| Method | Path | Permission |
|---|---|---|
| GET | §/v1/mail/mailboxes§ | any |
| GET | §/v1/mail/mailboxes/{id}/folders§ | read |
| GET | §/v1/mail/mailboxes/{id}/messages?folder=INBOX&q=&from=&to=&subject=&unread=&flagged=&since=&before=&limit=25&cursor=§ | read |
| GET | §/v1/mail/mailboxes/{id}/messages/{messageId}§ | read |
| GET | §/v1/mail/mailboxes/{id}/messages/{messageId}/attachments/{index}§ | read |
| POST | §/v1/mail/mailboxes/{id}/send§ | send |
| POST | §/v1/mail/mailboxes/{id}/messages/{messageId}/reply§ | send |
| PATCH | §/v1/mail/mailboxes/{id}/messages/{messageId}§ | organize |
| POST | §/v1/mail/mailboxes/{id}/drafts§ | organize |
| DELETE | §/v1/mail/mailboxes/{id}/messages/{messageId}?permanent=false§ | delete |

§§§json
{"to": ["ada@example.com"], "cc": [], "bcc": [], "subject": "Hello", "text": "Plain body", "html": "<p>Optional</p>",
 "attachments": [{"filename": "notes.txt", "contentType": "text/plain", "content": "<base64>"}]}
§§§

At most 100 recipients and 20 MB of attachments. Optional send fields: §replyTo§, §headers§ (only §Auto-Submitted§,
§X-Auto-Response-Suppress§, §Precedence§, §List-Unsubscribe§,
§List-Unsubscribe-Post§ and §List-Id§) and §"saveToSent": false§ to skip the copy
in Sent, for automated mail.

Listings return §{"folder", "total", "messages": [{"id", "subject", "from", "to", "date", "seen", "flagged", …}], "nextCursor"}§;
pass §nextCursor§ back as §cursor§ for the next page. Reading a message does not
mark it read. A reply takes §{"text", "html", "replyAll"}§ and keeps the thread.
An update takes §{"seen", "flagged", "folder"}§. Delete moves to Trash unless
§permanent=true§.

### MCP

§{{base}}/mcp§ is a streamable-HTTP MCP server with the same key as a Bearer
token. It lists only the tools the key may use: §mail_list_mailboxes§,
§mail_list_folders§, §mail_search§, §mail_read§, §mail_get_attachment§,
§mail_send§, §mail_reply§, §mail_update§, §mail_save_draft§, §mail_delete§.

### Email errors

| Status | Code | What to do |
|---|---|---|
| 400 | §NO_RECIPIENTS§, §INVALID_RECIPIENT§, §TOO_MANY_RECIPIENTS§, §EMPTY_MESSAGE§ | Fix the message. |
| 403 | §MAIL_NOT_ALLOWED§, §MAIL_PERMISSION§ | The key has no email access, or not this permission on the mailbox. Ask the owner. |
| 404 | §MAILBOX_NOT_FOUND§, §MESSAGE_NOT_FOUND§ | The mailbox is not one this key may use, or the message id is unknown. |
| 404 | §MESSAGE_GONE§ | The folder was rebuilt on the server. List the messages again. |
| 404 | §FOLDER_NOT_FOUND§ | The mail folder does not exist. List the folders. |
| 409 | §NO_TRASH_FOLDER§, §NO_DRAFTS_FOLDER§ | The mailbox has no such folder. Delete with §permanent=true§, or create the folder. |
| 413 | §MESSAGE_TOO_LARGE§ | Send less. |
| 502 | §MAIL_SEND_FAILED§, §MAIL_SERVER_UNAVAILABLE§, §MAIL_SERVER_ERROR§ | The mail server refused or could not be reached. Retry later. |
`
