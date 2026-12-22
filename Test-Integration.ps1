#!/usr/bin/env pwsh

<#
.SYNOPSIS
    Runs integration tests for the Traefik RealIP Plugin

.DESCRIPTION
    This script starts the Docker Compose services, waits for them to be ready,
    runs the integration tests, and then cleans up the services.

.PARAMETER SkipDockerCleanup
    Skip stopping Docker services after tests complete (useful for debugging)

.PARAMETER SkipWait
    Skip waiting for services to be ready (assumes they're already running)

.PARAMETER TestPath
    Path to the Pester test file (defaults to ./scripts/integration-tests.Tests.ps1)

.EXAMPLE
    ./Test-Integration.ps1
    Runs the full integration test suite

.EXAMPLE
    ./Test-Integration.ps1 -SkipDockerCleanup
    Runs tests but leaves Docker services running for debugging

.EXAMPLE
    ./Test-Integration.ps1 -SkipWait
    Runs tests assuming services are already running
#>

[CmdletBinding()]
param(
    [switch]$SkipDockerCleanup,
    [switch]$SkipWait,
    [string]$TestPath = "./scripts/integration-tests.Tests.ps1"
)

$ErrorActionPreference = "Stop"

# Colors for output
$Colors = @{
    Info = "Cyan"
    Success = "Green"
    Warning = "Yellow"
    Error = "Red"
}

function Write-Step {
    param(
        [string]$Message,
        [string]$Color = "Info"
    )
    Write-Host "==> $Message" -ForegroundColor $Colors[$Color]
}

function Wait-ForService {
    param(
        [string]$Url,
        [string]$ServiceName,
        [int]$TimeoutSeconds = 60,
        [int]$IntervalSeconds = 2
    )

    Write-Step "Waiting for $ServiceName to be ready at $Url..." "Info"
    
    $stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
    
    do {
        try {
            $response = Invoke-WebRequest -Uri $Url -Method GET -TimeoutSec 5 -ErrorAction Stop
            if ($response.StatusCode -eq 200) {
                Write-Step "$ServiceName is ready!" "Success"
                return $true
            }
        }
        catch {
            # Service not ready yet, continue waiting
        }
        
        Start-Sleep -Seconds $IntervalSeconds
        Write-Host "." -NoNewline
        
    } while ($stopwatch.Elapsed.TotalSeconds -lt $TimeoutSeconds)
    
    Write-Host ""
    Write-Step "$ServiceName failed to become ready within $TimeoutSeconds seconds" "Error"
    return $false
}

function Test-DockerCompose {
    try {
        docker-compose --version | Out-Null
        return $true
    }
    catch {
        try {
            docker compose version | Out-Null
            return $true
        }
        catch {
            return $false
        }
    }
}

function Get-DockerComposeCommand {
    try {
        docker-compose --version | Out-Null
        return "docker-compose"
    }
    catch {
        try {
            docker compose version | Out-Null
            return "docker compose"
        }
        catch {
            return "docker-compose"  # Fallback to v1 syntax
        }
    }
}

# Main execution
try {
    Write-Step "Starting Traefik RealIP Plugin Integration Tests" "Info"
    
    # Check if Docker Compose is available
    if (-not (Test-DockerCompose)) {
        throw "Docker Compose is not available. Please install Docker Compose."
    }
    
    $dockerComposeCmd = Get-DockerComposeCommand
    Write-Step "Using Docker Compose command: $dockerComposeCmd" "Info"
    
    if (-not $SkipWait) {
        # Start services
        Write-Step "Starting Docker Compose services..." "Info"
        if ($dockerComposeCmd -eq "docker compose") {
            docker compose up -d --build
        } else {
            docker-compose up -d --build
        }
        if ($LASTEXITCODE -ne 0) {
            throw "Failed to start Docker Compose services"
        }
        
        # Wait for services to be ready
        $services = @(
            @{ Url = "http://localhost:8080/api/rawdata"; Name = "Traefik API" },
            @{ Url = "http://localhost/"; Name = "Whoami Service" }
        )
        
        foreach ($service in $services) {
            if (-not (Wait-ForService -Url $service.Url -ServiceName $service.Name)) {
                throw "Service $($service.Name) failed to start"
            }
        }
    }
    
    # Run integration tests
    Write-Step "Running integration tests..." "Info"
    
    # Create a simple integration test inline since we don't have Pester
    $testResults = @()
    
    # Test 1: Basic functionality - Plugin should be working and setting X-Real-IP
    try {
        Write-Step "Test 1: Plugin functionality - X-Real-IP header should be set" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/" -TimeoutSec 10
        # Traefik also sets X-Real-IP, so the diagnostics header is what shows that the plugin ran
        if ($response.Content -match "X-Real-Ip-Diagnostics: source=gateway, ip=connection, reason=no-valid-header") {
            Write-Step "✓ Test 1 PASSED: Plugin is working - X-Real-IP header is set" "Success"
            $testResults += @{ Test = "Plugin Working"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 1 FAILED: Plugin not working - X-Real-IP header not found" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "Plugin Working"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 1 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "Plugin Working"; Status = "FAILED" }
    }
    
    # Test 2: CF-Connecting-IP header (this should work as Traefik doesn't override it)
    try {
        Write-Step "Test 2: CF-Connecting-IP header processing" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/" -Headers @{"CF-Connecting-IP" = "198.51.100.1"} -TimeoutSec 10
        if ($response.Content -match "X-Real-Ip: 198.51.100.1") {
            Write-Step "✓ Test 2 PASSED: CF-Connecting-IP correctly processed" "Success"
            $testResults += @{ Test = "CF-Connecting-IP"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 2 FAILED: CF-Connecting-IP not processed correctly" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "CF-Connecting-IP"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 2 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "CF-Connecting-IP"; Status = "FAILED" }
    }
    
    # Test 3: Custom header that Traefik doesn't override
    try {
        Write-Step "Test 3: Custom X-Client-IP header processing" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/" -Headers @{"X-Client-IP" = "203.0.113.1"} -TimeoutSec 10
        if ($response.Content -match "X-Real-Ip: 203.0.113.1") {
            Write-Step "✓ Test 3 PASSED: X-Client-IP correctly processed" "Success"
            $testResults += @{ Test = "Custom X-Client-IP"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 3 FAILED: X-Client-IP not processed correctly" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "Custom X-Client-IP"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 3 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "Custom X-Client-IP"; Status = "FAILED" }
    }
    
    # Test 4: Header priority - CF-Connecting-IP should take precedence over X-Client-IP
    try {
        Write-Step "Test 4: Header priority testing" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/" -Headers @{
            "CF-Connecting-IP" = "198.51.100.1"
            "X-Client-IP" = "203.0.113.1"
        } -TimeoutSec 10
        if ($response.Content -match "X-Real-Ip: 198.51.100.1") {
            Write-Step "✓ Test 4 PASSED: CF-Connecting-IP takes precedence" "Success"
            $testResults += @{ Test = "Header Priority"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 4 FAILED: Wrong header priority" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "Header Priority"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 4 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "Header Priority"; Status = "FAILED" }
    }
    
    # Test 5: Custom header name
    try {
        Write-Step "Test 5: Custom header name (X-Client-IP)" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/custom" -Headers @{
            "CF-Connecting-IP" = "203.0.113.1"
        } -TimeoutSec 10
        if ($response.Content -match "X-Client-Ip: 203.0.113.1") {
            Write-Step "✓ Test 5 PASSED: Custom header name works" "Success"
            $testResults += @{ Test = "Custom Header Name"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 5 FAILED: Custom header name not working" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "Custom Header Name"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 5 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "Custom Header Name"; Status = "FAILED" }
    }
    
    # Test 6: Disabled plugin
    try {
        Write-Step "Test 6: Disabled plugin should not modify headers" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/disabled" -Headers @{
            "CF-Connecting-IP" = "203.0.113.1"
        } -TimeoutSec 10
        if ($response.Content -notmatch "X-Real-Ip: 203.0.113.1") {
            Write-Step "✓ Test 6 PASSED: Disabled plugin doesn't modify headers" "Success"
            $testResults += @{ Test = "Disabled Plugin"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 6 FAILED: Disabled plugin still modifying headers" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "Disabled Plugin"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 6 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "Disabled Plugin"; Status = "FAILED" }
    }
    
    # Test 7: IP with port number
    try {
        Write-Step "Test 7: IP with port number should be cleaned" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/" -Headers @{"CF-Connecting-IP" = "203.0.113.1:8080"} -TimeoutSec 10
        if ($response.Content -match "X-Real-Ip: 203.0.113.1") {
            Write-Step "✓ Test 7 PASSED: Port number correctly stripped" "Success"
            $testResults += @{ Test = "IP with Port"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 7 FAILED: Port number not stripped correctly" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "IP with Port"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 7 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "IP with Port"; Status = "FAILED" }
    }
    
    # Test 8: IPv6 address
    try {
        Write-Step "Test 8: IPv6 address processing" "Info"
        $response = Invoke-WebRequest -Uri "http://localhost/" -Headers @{"CF-Connecting-IP" = "2001:db8::1"} -TimeoutSec 10
        if ($response.Content -match "X-Real-Ip: 2001:db8::1") {
            Write-Step "✓ Test 8 PASSED: IPv6 address correctly processed" "Success"
            $testResults += @{ Test = "IPv6 Address"; Status = "PASSED" }
        } else {
            Write-Step "✗ Test 8 FAILED: IPv6 address not processed correctly" "Error"
            Write-Host "Response content: $($response.Content)" -ForegroundColor Yellow
            $testResults += @{ Test = "IPv6 Address"; Status = "FAILED" }
        }
    }
    catch {
        Write-Step "✗ Test 8 FAILED: $($_.Exception.Message)" "Error"
        $testResults += @{ Test = "IPv6 Address"; Status = "FAILED" }
    }
    
    # Tests 9+: recommended setup, realip on the entrypoint (8081 = trusted peer, 8082 = untrusted peer)
    $entrypointCases = @(
        @{ Name = "Forged X-Forwarded-For is ignored"; Url = "http://localhost:8081/"
           Headers = @{ "X-Forwarded-For" = "1.1.1.1, 203.0.113.7, 198.51.100.20" }; Match = "X-Real-Ip: 203\.0\.113\.7\s" },
        @{ Name = "True-Client-IP has priority"; Url = "http://localhost:8081/"
           Headers = @{ "True-Client-IP" = "203.0.113.9"; "X-Forwarded-For" = "203.0.113.7" }; Match = "X-Real-Ip: 203\.0\.113\.9\s" },
        @{ Name = "Forged X-Real-IP is overwritten"; Url = "http://localhost:8081/"
           Headers = @{ "X-Real-IP" = "1.1.1.1"; "X-Forwarded-For" = "203.0.113.7" }; Match = "X-Real-Ip: 203\.0\.113\.7\s" },
        @{ Name = "Alias X_Real_Ip is deleted"; Url = "http://localhost:8081/"
           Headers = @{ "X_Real_Ip" = "1.1.1.1" }; NotMatch = "X_Real_Ip" },
        @{ Name = "Untrusted peer cannot use headers"; Url = "http://localhost:8082/"
           Headers = @{ "True-Client-IP" = "203.0.113.9"; "X-Forwarded-For" = "203.0.113.7" }; NotMatch = "X-Real-Ip: 203\." },
        @{ Name = "ipAllowList sees the client"; Url = "http://localhost:8081/allowlist"
           Headers = @{ "X-Forwarded-For" = "203.0.113.7" }; Status = 200 },
        @{ Name = "ipAllowList rejects another client"; Url = "http://localhost:8081/allowlist"
           Headers = @{ "X-Forwarded-For" = "203.0.113.7, 192.0.2.1" }; Status = 403 },
        @{ Name = "ipAllowList cannot be bypassed"; Url = "http://localhost:8082/allowlist"
           Headers = @{ "True-Client-IP" = "203.0.113.7"; "X-Forwarded-For" = "203.0.113.7" }; Status = 403 },
        # Several sources (8083 = the peer is the second source, 8084 = the peer is in none)
        @{ Name = "Source reads only its header"; Url = "http://localhost:8083/"
           Headers = @{ "CF-Connecting-IP" = "203.0.113.7"; "True-Client-IP" = "1.1.1.1"; "X-Real-IP" = "1.1.1.1" }; Match = "X-Real-Ip: 203\.0\.113\.7\s" },
        @{ Name = "Backend gets a clean X-Forwarded-For"; Url = "http://localhost:8083/"
           Headers = @{ "CF-Connecting-IP" = "203.0.113.7"; "X-Forwarded-For" = "1.1.1.1" }; Match = "X-Forwarded-For: 203\.0\.113\.7\s" },
        @{ Name = "Source: ipAllowList sees the client"; Url = "http://localhost:8083/allowlist"
           Headers = @{ "CF-Connecting-IP" = "203.0.113.7" }; Status = 200 },
        @{ Name = "Source: other header is not used"; Url = "http://localhost:8083/allowlist"
           Headers = @{ "True-Client-IP" = "203.0.113.7" }; Status = 403 },
        @{ Name = "Direct traffic cannot use headers"; Url = "http://localhost:8084/allowlist"
           Headers = @{ "CF-Connecting-IP" = "203.0.113.7"; "True-Client-IP" = "203.0.113.7" }; Status = 403 },
        @{ Name = "Direct traffic uses the connection"; Url = "http://localhost:8084/"
           Headers = @{ "CF-Connecting-IP" = "203.0.113.7" }; Match = "X-Real-Ip: (10|172|192)\."; NotMatch = "X-Real-Ip: 203\." },
        @{ Name = "Forged diagnostics are overwritten"; Url = "http://localhost:8083/"
           Headers = @{ "CF-Connecting-IP" = "203.0.113.7"; "X-Real-IP-Diagnostics" = "source=forged" }
           Match = "X-Real-Ip-Diagnostics: source=cloudflare, ip=CF-Connecting-IP, peer=(10|172|192)\."; NotMatch = "forged" },
        # Only the CDN is accepted (8085 = the peer is not in its ranges)
        @{ Name = "Direct traffic is rejected"; Url = "http://localhost:8085/"
           Headers = @{ "True-Client-IP" = "203.0.113.7" }; Status = 470; NotMatch = "X-Real-Ip" },
        # A visitor of a source cannot forge the other headers, although the entrypoint has insecure
        @{ Name = "Source: forged headers are deleted"; Url = "http://localhost:8081/"
           Headers = @{ "True-Client-IP" = "203.0.113.7"; "X-Forwarded-For" = "1.1.1.1"; "X-Forwarded-Host" = "forged"; "X-Forwarded-Prefix" = "/forged"
                        "X-Forwarded-Tls-Client-Cert" = "forged"; "X-Forwarded-Proto" = "https" }
           Match = "X-Forwarded-For: 203\.0\.113\.7\s[\s\S]*X-Forwarded-Proto: http\s"; NotMatch = "forged|1\.1\.1\.1" },
        @{ Name = "Headers of other sources are deleted"; Url = "http://localhost:8083/"
           Headers = @{ "CF-Connecting-IP" = "203.0.113.7"; "True-Client-IP" = "1.1.1.1"; "X_Real_IP" = "1.1.1.1"; "X.Real.IP" = "1.1.1.1" }; NotMatch = "1\.1\.1\.1" },
        @{ Name = "Direct traffic loses the source headers"; Url = "http://localhost:8084/"
           Headers = @{ "CF-Connecting-IP" = "1.1.1.1"; "True-Client-IP" = "1.1.1.1" }; NotMatch = "1\.1\.1\.1" },
        # Load balancer (8087). Traefik fills X-Real-IP with the peer when it is missing
        @{ Name = "X-Real-IP of a load balancer"; Url = "http://localhost:8087/"
           Headers = @{ "Host" = "app.example.com"; "X-Real-IP" = "203.0.113.7"; "X-Forwarded-Proto" = "https" }
           Match = "X-Forwarded-For: 203\.0\.113\.7, [\s\S]*X-Forwarded-Port: 443\s[\s\S]*X-Forwarded-Proto: https\s[\s\S]*source=lb, ip=X-Real-IP" },
        @{ Name = "X-Forwarded-For without X-Real-IP"; Url = "http://localhost:8087/"
           Headers = @{ "X-Forwarded-For" = "203.0.113.7" }; Match = "X-Real-Ip: 203\.0\.113\.7\s[\s\S]*source=lb, ip=X-Forwarded-For" },
        @{ Name = "Required header is missing"; Url = "http://localhost:8087/"; Headers = @{}; Status = 403 },
        @{ Name = "Misspelled option is not served"; Url = "http://localhost:8088/"; Headers = @{}; Status = 404 },
        @{ Name = "Misspelled source option is not served"; Url = "http://localhost:8088/source"; Headers = @{}; Status = 404 }
    )
    foreach ($case in $entrypointCases) {
        $status = "FAILED"
        try {
            $response = Invoke-WebRequest -Uri $case.Url -Headers $case.Headers -TimeoutSec 10 -SkipHttpErrorCheck
            $expectedStatus = if ($case.Status) { $case.Status } else { 200 }
            if ($response.StatusCode -eq $expectedStatus -and
                (-not $case.Match -or $response.Content -match $case.Match) -and
                (-not $case.NotMatch -or $response.Content -notmatch $case.NotMatch)) {
                $status = "PASSED"
            } else {
                Write-Host "HTTP $($response.StatusCode): $($response.Content)" -ForegroundColor Yellow
            }
        }
        catch {
            Write-Host $_.Exception.Message -ForegroundColor Yellow
        }
        $testResults += @{ Test = $case.Name; Status = $status }
    }

    # With forwardedHeaders.insecure (8082), a direct visitor must leave the same headers in the backend as on an
    # entrypoint where Traefik itself deletes them (8084). X-Forwarded-Scheme is corrected instead of deleted.
    $forged = @{ "Host" = "app.example.com" }
    @("X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Method", "X-Forwarded-Port", "X-Forwarded-Prefix", "X-Forwarded-Proto",
      "X-Forwarded-Scheme", "X-Forwarded-Server", "X-Forwarded-Tls-Client-Cert", "X-Forwarded-Tls-Client-Cert-Info", "X-Forwarded-Uri",
      "X-Real-IP", "X_Forwarded_Proto", "X_Forwarded_Server", "X_Real_IP") | ForEach-Object { $forged[$_] = "forged" }
    $received = foreach ($port in 8082, 8084) {
        $content = (Invoke-WebRequest -Uri "http://localhost:$port/" -Headers $forged -TimeoutSec 10 -SkipHttpErrorCheck).Content
        , @($content -split "`r?`n" | Where-Object { $_ -match "^X[-_]" -and $_ -ne "X-Forwarded-Scheme: http" } | Sort-Object)
    }
    $same = ($received[0] -join "`n") -eq ($received[1] -join "`n")
    if ($same -and $received[0].Count -ge 6 -and ($received[0] -join "`n") -notmatch "forged") {
        $testResults += @{ Test = "Forged X-Forwarded-* are reset"; Status = "PASSED" }
    } else {
        Write-Host "insecure:`n$($received[0] -join "`n")`nreference:`n$($received[1] -join "`n")" -ForegroundColor Yellow
        $testResults += @{ Test = "Forged X-Forwarded-* are reset"; Status = "FAILED" }
    }

    $content = (Invoke-WebRequest -Uri "https://localhost:8086/" -SkipCertificateCheck -TimeoutSec 10 -SkipHttpErrorCheck -Headers @{
        "Host" = "app.example.com"; "X-Forwarded-Proto" = "http"; "X-Forwarded-Port" = "80" }).Content
    $status = if ($content -match "X-Forwarded-Proto: https\s" -and $content -match "X-Forwarded-Port: 443\s") { "PASSED" } else { Write-Host $content; "FAILED" }
    $testResults += @{ Test = "X-Forwarded-Proto of a TLS connection"; Status = $status }

    # The access log says how the client IP was chosen, also for the requests that realip rejects
    $id = [System.Guid]::NewGuid().ToString().Substring(0, 8)
    $logCases = @(
        @{ Name = "Access log, source"; Port = 8083; Headers = @{ "CF-Connecting-IP" = "203.0.113.100" }; Status = 200
           ClientIP = "^203\.0\.113\.100$"; Diagnostics = "source=cloudflare, ip=CF-Connecting-IP" },
        @{ Name = "Access log, missing header"; Port = 8083; Headers = @{}; Status = 200
           ClientIP = "^(10|172|192)\."; Diagnostics = "source=cloudflare, ip=connection, reason=no-valid-header" },
        @{ Name = "Access log, direct"; Port = 8084; Headers = @{ "CF-Connecting-IP" = "1.1.1.1" }; Status = 200
           ClientIP = "^(10|172|192)\."; Diagnostics = "source=direct, ip=connection" },
        @{ Name = "Access log, rejected"; Port = 8085; Headers = @{ "True-Client-IP" = "1.1.1.1"; "X-Real-IP-Diagnostics" = "source=akamai" }; Status = 470
           ClientIP = "^(10|172|192)\."; Diagnostics = "source=direct, ip=connection, action=rejected" }
    )
    foreach ($case in $logCases) {
        Invoke-WebRequest -Uri "http://localhost:$($case.Port)/$id" -Headers $case.Headers -TimeoutSec 10 -SkipHttpErrorCheck | Out-Null
    }
    Start-Sleep -Seconds 2
    $logEntries = @(Get-Content "./logs/access.log" | Where-Object { $_ -match "/$id" } | ForEach-Object { $_ | ConvertFrom-Json })
    foreach ($case in $logCases) {
        $status = "FAILED"
        $entry = $logEntries | Where-Object { $_.RequestPort -eq $case.Port -and $_.'request_X-Real-Ip-Diagnostics' -match "^$($case.Diagnostics), peer=(10|172|192)\.[\d.]+$" }
        if (@($entry).Count -eq 1 -and $entry.DownstreamStatus -eq $case.Status -and $entry.'request_X-Real-Ip' -match $case.ClientIP) {
            $status = "PASSED"
        } else {
            Write-Host "Expected '$($case.Diagnostics)' on port $($case.Port), found: $($logEntries | ConvertTo-Json -Compress)" -ForegroundColor Yellow
        }
        $testResults += @{ Test = $case.Name; Status = $status }
    }

    # Summary
    Write-Step "Integration Test Results:" "Info"
    $passedTests = ($testResults | Where-Object { $_.Status -eq "PASSED" }).Count
    $failedTests = ($testResults | Where-Object { $_.Status -eq "FAILED" }).Count
    $skippedTests = ($testResults | Where-Object { $_.Status -eq "SKIPPED" }).Count
    $totalTests = $testResults.Count
    
    foreach ($result in $testResults) {
        $color = switch ($result.Status) {
            "PASSED" { "Success" }
            "SKIPPED" { "Warning" }
            default { "Error" }
        }
        Write-Step "$($result.Test): $($result.Status)" $color
    }
    
    Write-Step "Tests completed: $passedTests passed, $failedTests failed, $skippedTests skipped, $totalTests total" "Info"
    
    if ($failedTests -gt 0) {
        Write-Step "Some tests failed!" "Error"
        $exitCode = 1
    } else {
        Write-Step "All tests passed!" "Success"
        $exitCode = 0
    }
}
catch {
    Write-Step "Integration test execution failed: $($_.Exception.Message)" "Error"
    Write-Step "Stack trace: $($_.ScriptStackTrace)" "Error"
    $exitCode = 1
}
finally {
    if (-not $SkipDockerCleanup) {
        Write-Step "Cleaning up Docker Compose services..." "Info"
        try {
            if ($dockerComposeCmd -eq "docker compose") {
                docker compose down
            } else {
                docker-compose down
            }
        }
        catch {
            Write-Step "Warning: Failed to clean up Docker services: $($_.Exception.Message)" "Warning"
        }
    } else {
        Write-Step "Skipping Docker cleanup (services still running)" "Warning"
    }
}

exit $exitCode
