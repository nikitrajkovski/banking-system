param(
    [string]$JavaBaseUrl = "http://localhost:8080/api/v1",
    [string]$GoBaseUrl = "http://localhost:8081/api/v1",
    [string]$CustomerEmail = "customer@example.com",
    [string]$AdminEmail = "admin@example.com",
    [string]$Password = "password123",
    [int]$StartupTimeoutSeconds = 120
)

$ErrorActionPreference = "Stop"
$InvariantCulture = [System.Globalization.CultureInfo]::InvariantCulture

function Write-Step {
    param([string]$Message)
    Write-Host "[smoke] $Message"
}

function Assert-True {
    param(
        [bool]$Condition,
        [string]$Message
    )

    if (-not $Condition) {
        throw $Message
    }
}

function Assert-Equal {
    param(
        [object]$Expected,
        [object]$Actual,
        [string]$Message
    )

    if ([string]$Expected -ne [string]$Actual) {
        throw "$Message Expected '$Expected', got '$Actual'."
    }
}

function Convert-ToDecimal {
    param([object]$Value)

    if ($null -eq $Value) {
        throw "Expected a decimal value, got null."
    }

    return [decimal]::Parse([string]$Value, $InvariantCulture)
}

function Invoke-ApiRequest {
    param(
        [string]$Method,
        [string]$Url,
        [hashtable]$Headers = @{},
        [object]$Body = $null
    )

    $request = @{
        Method = $Method
        Uri = $Url
        Headers = $Headers
        TimeoutSec = 30
    }

    if ($null -ne $Body) {
        $request.Body = ($Body | ConvertTo-Json -Depth 8 -Compress)
        $request.ContentType = "application/json"
    }

    return Invoke-RestMethod @request
}

function Wait-ForLogin {
    param(
        [string]$Name,
        [string]$BaseUrl,
        [string]$Email,
        [string]$Password,
        [int]$TimeoutSeconds
    )

    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    $lastError = $null

    while ((Get-Date) -lt $deadline) {
        try {
            $token = Invoke-ApiRequest `
                -Method "Post" `
                -Url "$BaseUrl/auth/login" `
                -Body @{ email = $Email; password = $Password }

            if (-not [string]::IsNullOrWhiteSpace([string]$token)) {
                return [string]$token
            }
        }
        catch {
            $lastError = $_.Exception.Message
        }

        Start-Sleep -Seconds 2
    }

    throw "$Name did not accept login for $Email within $TimeoutSeconds seconds. Last error: $lastError"
}

function Invoke-BankingSmokeFlow {
    param(
        [string]$Name,
        [string]$BaseUrl
    )

    Write-Step "${Name}: waiting for customer login"
    $customerToken = Wait-ForLogin `
        -Name $Name `
        -BaseUrl $BaseUrl `
        -Email $CustomerEmail `
        -Password $Password `
        -TimeoutSeconds $StartupTimeoutSeconds
    Assert-True ($customerToken -match "^[^.]+\.[^.]+\.[^.]+$") "$Name returned an invalid customer JWT."

    Write-Step "${Name}: waiting for admin login"
    $adminToken = Wait-ForLogin `
        -Name $Name `
        -BaseUrl $BaseUrl `
        -Email $AdminEmail `
        -Password $Password `
        -TimeoutSeconds $StartupTimeoutSeconds
    Assert-True ($adminToken -match "^[^.]+\.[^.]+\.[^.]+$") "$Name returned an invalid admin JWT."

    $customerHeaders = @{ Authorization = "Bearer $customerToken" }
    $adminHeaders = @{ Authorization = "Bearer $adminToken" }

    Write-Step "${Name}: checking current customer profile"
    $me = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/auth/me" -Headers $customerHeaders
    Assert-Equal $CustomerEmail $me.email "$Name current user email mismatch."
    Assert-Equal "CUSTOMER" $me.role "$Name current user role mismatch."

    Write-Step "${Name}: checking seeded account"
    $account = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/accounts/1" -Headers $customerHeaders
    Assert-Equal 1 $account.id "$Name account id mismatch."
    Assert-Equal "ACTIVE" $account.status "$Name account status mismatch."

    $balanceBefore = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/accounts/1/balance" -Headers $customerHeaders
    $startingBalance = Convert-ToDecimal $balanceBefore.balance
    Assert-Equal "MKD" $balanceBefore.currency "$Name account currency mismatch."

    Write-Step "${Name}: checking account statement"
    $statement = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/accounts/1/statement?size=5" -Headers $customerHeaders
    Assert-True ($null -ne $statement.content) "$Name account statement did not return page content."

    Write-Step "${Name}: creating deposit"
    $deposit = Invoke-ApiRequest `
        -Method "Post" `
        -Url "$BaseUrl/transactions/deposit" `
        -Headers $customerHeaders `
        -Body @{
            accountId = 1
            amount = 25.00
            currency = "MKD"
            description = "Smoke deposit"
        }
    Assert-Equal "DEPOSIT" $deposit.type "$Name deposit type mismatch."
    Assert-Equal "CREDIT" $deposit.direction "$Name deposit direction mismatch."
    Assert-Equal "SUCCESS" $deposit.status "$Name deposit status mismatch."

    Write-Step "${Name}: creating withdrawal"
    $withdrawal = Invoke-ApiRequest `
        -Method "Post" `
        -Url "$BaseUrl/transactions/withdraw" `
        -Headers $customerHeaders `
        -Body @{
            accountId = 1
            amount = 5.00
            currency = "MKD"
            description = "Smoke withdrawal"
        }
    Assert-Equal "WITHDRAWAL" $withdrawal.type "$Name withdrawal type mismatch."
    Assert-Equal "DEBIT" $withdrawal.direction "$Name withdrawal direction mismatch."
    Assert-Equal "SUCCESS" $withdrawal.status "$Name withdrawal status mismatch."

    Write-Step "${Name}: creating transfer"
    $transfer = Invoke-ApiRequest `
        -Method "Post" `
        -Url "$BaseUrl/transfers" `
        -Headers $customerHeaders `
        -Body @{
            fromAccountId = 1
            toAccountId = 2
            amount = 3.00
            currency = "MKD"
            description = "Smoke transfer"
        }
    Assert-Equal 1 $transfer.fromAccountId "$Name transfer source mismatch."
    Assert-Equal 2 $transfer.toAccountId "$Name transfer target mismatch."
    Assert-Equal "SUCCESS" $transfer.status "$Name transfer status mismatch."

    Write-Step "${Name}: listing merchants"
    $merchants = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/merchants" -Headers $customerHeaders
    Assert-True ($merchants.Count -ge 1) "$Name expected at least one seeded merchant."

    Write-Step "${Name}: creating purchase"
    $purchase = Invoke-ApiRequest `
        -Method "Post" `
        -Url "$BaseUrl/purchases" `
        -Headers $customerHeaders `
        -Body @{
            accountId = 1
            merchantId = 1
            amount = 2.00
            currency = "MKD"
            description = "Smoke purchase"
        }
    Assert-Equal 1 $purchase.accountId "$Name purchase account mismatch."
    Assert-Equal 1 $purchase.merchantId "$Name purchase merchant mismatch."
    Assert-Equal "SUCCESS" $purchase.status "$Name purchase status mismatch."

    Write-Step "${Name}: triggering fraud review"
    $fraudDeposit = Invoke-ApiRequest `
        -Method "Post" `
        -Url "$BaseUrl/transactions/deposit" `
        -Headers $customerHeaders `
        -Body @{
            accountId = 1
            amount = 10001.00
            currency = "MKD"
            description = "Smoke fraud threshold"
        }
    Assert-Equal "DEPOSIT" $fraudDeposit.type "$Name fraud deposit type mismatch."
    Assert-Equal "SUCCESS" $fraudDeposit.status "$Name fraud deposit status mismatch."

    Write-Step "${Name}: checking final balance delta"
    $balanceAfter = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/accounts/1/balance" -Headers $customerHeaders
    $endingBalance = Convert-ToDecimal $balanceAfter.balance
    $expectedEndingBalance = $startingBalance + [decimal]10016.00
    Assert-True ($endingBalance -eq $expectedEndingBalance) "$Name final balance mismatch. Expected $expectedEndingBalance, got $endingBalance."

    Write-Step "${Name}: checking admin stats"
    $stats = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/admin/stats" -Headers $adminHeaders
    Assert-True ([int64]$stats.users -ge 3) "$Name expected at least three users."
    Assert-True ([int64]$stats.accounts -ge 3) "$Name expected at least three accounts."
    Assert-True ([int64]$stats.transactions -ge 1) "$Name expected transactions in admin stats."
    Assert-True ([int64]$stats.auditLogs -ge 1) "$Name expected audit logs in admin stats."

    Write-Step "${Name}: checking audit logs"
    $auditLogs = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/audit-logs?size=5" -Headers $adminHeaders
    Assert-True ([int64]$auditLogs.totalElements -ge 1) "$Name expected at least one audit log."

    Write-Step "${Name}: checking fraud checks"
    $fraudChecks = Invoke-ApiRequest -Method "Get" -Url "$BaseUrl/fraud-checks?size=5" -Headers $adminHeaders
    Assert-True ([int64]$fraudChecks.totalElements -ge 1) "$Name expected at least one fraud check."

    Write-Step "${Name}: smoke flow passed"
}

Invoke-BankingSmokeFlow -Name "Java API" -BaseUrl $JavaBaseUrl
Invoke-BankingSmokeFlow -Name "Go API" -BaseUrl $GoBaseUrl

Write-Step "All smoke flows passed."
