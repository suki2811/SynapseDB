# Start 3 nodes in the background
Start-Process -NoNewWindow -FilePath "..\go\bin\go.exe" -ArgumentList "run cmd/node/main.go --port 8001 --data data/node1"
Start-Process -NoNewWindow -FilePath "..\go\bin\go.exe" -ArgumentList "run cmd/node/main.go --port 8002 --data data/node2"
Start-Process -NoNewWindow -FilePath "..\go\bin\go.exe" -ArgumentList "run cmd/node/main.go --port 8003 --data data/node3"

Write-Host "Waiting for nodes to start..."
Start-Sleep -Seconds 5

# Start gateway
Start-Process -NoNewWindow -FilePath "..\go\bin\go.exe" -ArgumentList "run cmd/gateway/main.go --port 8000"

Write-Host "Backend is running!"
