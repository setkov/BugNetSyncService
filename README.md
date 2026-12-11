## BugNetSyncService
Is a microservice for sync messages and attachments from BugNet HelpDesk system to TFS. Send status and error message to MSTeams or Telegram. Send email notifications about issue status changes.

###### Sync sequence diagram:
![Sync sequence diagram](https://github.com/setkov/BugNetSyncService/blob/master/SequenceDiagram.png)

###### Email notifications:
When a message with the operation `change status` is pulled from the BugNet queue, the service sends an HTML email about the issue status change.

###### Configuration:
set by a file in the root directory
config.json
```
{
  "ApplicationVersion": "developer",
  "ConnectionString": "server=BugNet_Server;database=BugNet_Database;user id=BugNet_User;password=BugNet_User_Password;",
  "AttachmentServiceUrl": "support.bug-net.com/Attachment",
  "TfsBaseUri": "http://tfs_url/tfs/DefaultCollection/",
  "TfsAuthorizationToken": "tfs_token",
  "MSTeamsWebhookUrl": "MSTeams webhook url",
  "TelegramToken": "token",
  "TelegramChatId": "chat_id",
  "IdleMode": false,
  "SmtpHost": "smtp_host",
  "SmtpPort": "587",
  "SmtpUser": "smtp_user",
  "SmtpPass": "smtp_user_password",
  "FromEmail": "bugnet-syncservice@example.com"
}
```
or set environment variables (replace values from config file)
```
APPLICATION_VERSION - service version, shown in the start log message
BUG_NET_CONNECTION_STRING - connection string to SQL server
BUG_NET_ATTACHMENT_SERVICE_URL - attachments service url
TFS_BASE_URI - TFS base uri
TFS_AUTHORIZATION_TOKEN - TFS authorization token
MSTEAMS_WEBHOOK_URL - MSTeams webhook url
TELEGRAM_TOKEN - Telegram token
TELEGRAM_CHAT_ID - Telegram chat id
IDLE_MODE - run service in idle mode (default value is false)
SMTP_HOST - SMTP server host, email notifications are disabled when empty
SMTP_PORT - SMTP server port, must be a number (for example 587)
SMTP_USER - SMTP user name
SMTP_PASS - SMTP user password
FROM_EMAIL - sender address of notification emails, email notifications are disabled when empty
```
###### Run service in docker
- get last docker image from [DockerHub](https://hub.docker.com/r/setkov/bug-net-sync-service/tags?page=1&ordering=last_updated)
- run the image using environment variables

###### View Message Queue
open in web browser link http://localhost:8080/