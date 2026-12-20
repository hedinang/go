# Mẫu conversation với MongoDB

Chạy MongoDB cục bộ rồi mở PowerShell tại thư mục project Go.

```powershell
$env:MONGODB_URI = "mongodb://localhost:27017"
$env:MONGODB_DATABASE = "chat_demo"
go run .
```

Mở PowerShell thứ hai để tạo nhóm và đọc lại theo UUID trong trường `conversation_id`.

```powershell
$url = "http://localhost:8080/conversations"
$body = @{
    type = "GROUP"
    conversationName = "Demo Go"
    creatorId = "u1"
    creatorName = "An"
    userIdsJoined = @("u2", "u3")
} | ConvertTo-Json
$created = Invoke-RestMethod -Method Post -Uri $url -ContentType "application/json" -Body $body
Invoke-RestMethod -Uri "$url/$($created.conversationId)"
```

API thêm người tạo và loại ID trùng. Với PERSONAL, danh sách sau khi xử lý phải có đúng hai người. GET chỉ trả về bản ghi ACTIVE.

Chỉ dùng với dữ liệu thử nghiệm vì mẫu chưa xác thực hoặc kiểm tra quyền thành viên. POST tăng bộ đếm trong database_sequence và ghi vào conversation, chưa tạo liên kết trong user_conversation. Khi bỏ cả hai biến môi trường, server chỉ bật các API cũ.
