# Local development build. No network downloads or signing keys in source.
param([string]$Sdk = "$env:LOCALAPPDATA\Android\Sdk", [string]$Jdk = "$env:ProgramFiles\Android\Android Studio\jbr")
$ErrorActionPreference = 'Stop'
$priorJavaOptions = $env:JAVA_TOOL_OPTIONS
Push-Location $PSScriptRoot
try {
    $env:JAVA_TOOL_OPTIONS = '-Xms16m -Xmx256m -XX:+UseSerialGC'
    $env:JAVA_HOME = $Jdk
    $env:Path = "$Jdk\bin;$env:Path"
    $tools = Join-Path $Sdk 'build-tools\36.0.0'
    $android = Join-Path $Sdk 'platforms\android-36\android.jar'
    $work = Join-Path $PSScriptRoot ('build\' + [guid]::NewGuid())
    $classes = Join-Path $work 'classes'
    $tests = Join-Path $work 'tests'
    New-Item -ItemType Directory -Force -Path $classes,$tests | Out-Null
    function Invoke-RelayBuildTool {
        $command = $args[0]
        $params = $args[1..($args.Count-1)]
        & $command @params
        if ($LASTEXITCODE -ne 0) { throw "$command failed" }
    }
    $src = 'src\org\xsui\relay'
    Invoke-RelayBuildTool javac -encoding UTF-8 -d $tests "$src\Deposit.java" tests\DepositTest.java
    Invoke-RelayBuildTool java -ea -cp $tests org.xsui.relay.DepositTest
    Invoke-RelayBuildTool "$tools\aapt2.exe" compile --dir res -o "$work\res.zip"
    Invoke-RelayBuildTool "$tools\aapt2.exe" link -I $android --manifest AndroidManifest.xml -o "$work\base.apk" "$work\res.zip"
    $files = (Get-ChildItem "$src\*.java").FullName
    Invoke-RelayBuildTool javac -encoding UTF-8 -source 8 -target 8 -bootclasspath "$tools\core-lambda-stubs.jar;$android" -d $classes @files
    Invoke-RelayBuildTool jar cf "$work\app.jar" -C $classes .
    Invoke-RelayBuildTool java -cp "$tools\lib\d8.jar" com.android.tools.r8.D8 --min-api 26 --lib $android --output $work "$work\app.jar"
    Invoke-RelayBuildTool jar uf "$work\base.apk" -C $work classes.dex
    Invoke-RelayBuildTool "$tools\zipalign.exe" -p 4 "$work\base.apk" "$work\aligned.apk"
    $debugKey = Join-Path $PSScriptRoot 'build\development.jks'
    if (!(Test-Path -LiteralPath $debugKey)) {
        Invoke-RelayBuildTool keytool -genkeypair -keyalg RSA -keysize 3072 -dname 'CN=xS-Pay Local Test' -alias relay -validity 3650 -keystore $debugKey -storepass android -keypass android
    }
    Invoke-RelayBuildTool java -jar "$tools\lib\apksigner.jar" sign --ks $debugKey --ks-pass pass:android --out build\xS-Pay-Relay.apk "$work\aligned.apk"
    Invoke-RelayBuildTool java -jar "$tools\lib\apksigner.jar" verify --verbose build\xS-Pay-Relay.apk
    Get-FileHash build\xS-Pay-Relay.apk
} finally {
    $env:JAVA_TOOL_OPTIONS = $priorJavaOptions
    Pop-Location
}
