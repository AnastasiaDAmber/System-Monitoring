# Инструкции по сборке

## Сборка для разных платформ

### Linux (amd64)
```bash
GOOS=linux GOARCH=amd64 go build -o bin/system-monitoring-daemon-linux-amd64 ./cmd/daemon
GOOS=linux GOARCH=amd64 go build -o bin/client-linux-amd64 ./cmd/client
```

### Linux (386)
```bash
GOOS=linux GOARCH=386 go build -o bin/system-monitoring-daemon-linux-386 ./cmd/daemon
GOOS=linux GOARCH=386 go build -o bin/client-linux-386 ./cmd/client
```

### macOS (darwin/amd64)
```bash
GOOS=darwin GOARCH=amd64 go build -o bin/system-monitoring-daemon-darwin-amd64 ./cmd/daemon
GOOS=darwin GOARCH=amd64 go build -o bin/client-darwin-amd64 ./cmd/client
```

### Windows (amd64)
```bash
GOOS=windows GOARCH=amd64 go build -o bin/system-monitoring-daemon-windows-amd64.exe ./cmd/daemon
GOOS=windows GOARCH=amd64 go build -o bin/client-windows-amd64.exe ./cmd/client
```

### Windows (386)
```bash
GOOS=windows GOARCH=386 go build -o bin/system-monitoring-daemon-windows-386.exe ./cmd/daemon
GOOS=windows GOARCH=386 go build -o bin/client-windows-386.exe ./cmd/client
```

## Сборка всех платформ

```bash
#!/bin/bash
platforms=("linux/amd64" "linux/386" "darwin/amd64" "windows/amd64" "windows/386")

for platform in "${platforms[@]}"
do
    platform_split=(${platform//\// })
    GOOS=${platform_split[0]}
    GOARCH=${platform_split[1]}
    output_name_daemon="system-monitoring-daemon-${GOOS}-${GOARCH}"
    output_name_client="client-${GOOS}-${GOARCH}"
    
    if [ $GOOS = "windows" ]; then
        output_name_daemon+='.exe'
        output_name_client+='.exe'
    fi
    
    env GOOS=$GOOS GOARCH=$GOARCH go build -o bin/$output_name_daemon ./cmd/daemon
    env GOOS=$GOOS GOARCH=$GOARCH go build -o bin/$output_name_client ./cmd/client
    
    if [ $? -ne 0 ]; then
        echo "An error has occurred! Aborting the script execution..."
        exit 1
    fi
done
```

