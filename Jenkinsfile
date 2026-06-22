// Speak — Jenkins CI/CD pipeline。
//
// 触发：Gitea push 到 main 分支时由 Gitea webhook → Jenkins Gitea 插件触发。
// 流程：checkout → docker buildx build（复用仓库 Dockerfile，默认多平台）→ push 到 hub.lifue.pve。
// 不含自动部署：镜像推送完成后，由人工在目标机器执行 docker compose pull && up -d。
//
// 前置条件（详见 README「CI/CD」章节）：
//   - Jenkins agent 可执行 docker 命令（挂载 docker.sock 或装 docker CLI），且支持 docker buildx
//   - 首次跨架构构建前需注册 QEMU（一次性）：
//       docker run --rm --privileged tonistiigi/binfmt --install all
//   - Jenkins 已创建凭据 ID = hub-lifue-pve-creds（hub.lifue.pve 的账密）
//   - 已安装 Gitea 插件，并配置好 webhook

pipeline {
    agent any

    // 手动触发时可选择目标平台；webhook 自动触发时 params 为空，由 environment 兜底为双平台。
    parameters {
        choice(
            name: 'PLATFORMS',
            choices: ['linux/amd64,linux/arm64', 'linux/amd64', 'linux/arm64'],
            description: '目标平台。默认双平台；多平台清单只能 push 到 registry（无法 --load 本地）。'
        )
    }

    environment {
        // 镜像仓库地址（不含 tag）。
        IMAGE = 'hub.lifue.pve/lifue/speak'
        // 版本号：优先用 git tag/commit，回退到 Jenkins 构建号，保证总有可读 tag。
        VERSION = sh(script: 'git describe --tags --always --dirty 2>/dev/null || echo jenkins-$BUILD_NUMBER', returnStdout: true).trim()
        // 目标平台：手动触发用 params，webhook（无 params）兜底为双平台。
        PLATFORMS = "${params.PLATFORMS ?: 'linux/amd64,linux/arm64'}"
        // Jenkins 中存储的 Docker Registry 凭据 ID。
        REGISTRY_CREDENTIALS = 'hub-lifue-pve-creds'
    }

    options {
        timestamps()
        // Docker 构建包含 npm ci + go build，给足时间。
        timeout(time: 30, unit: 'MINUTES')
        // 同一分支不要并发构建。
        disableConcurrentBuilds()
        buildDiscarder(logRotator(numToKeepStr: '20'))
    }

    // 仅 main 分支触发完整构建。其它分支（如 PR / 功能分支）不会跑这个 stage。
    stages {
        stage('构建并推送镜像') {
            // 触发条件：
            //   - 多分支/webhook 推送且分支为 main 时构建（保留「仅 main 构建」的保护意图）
            //   - 手动 Build Now 或普通 Pipeline（无 BRANCH_NAME 上下文）时也放行
            //     否则 when { branch 'main' } 会因 env.BRANCH_NAME 为 null 而恒为 false，导致 stage 被跳过。
            when {
                anyOf {
                    branch 'main'
                    expression { env.BRANCH_NAME == null }
                }
            }
            steps {
                echo "==> 版本号: ${VERSION}"
                echo "==> 目标平台: ${PLATFORMS}"

                // 单步多平台构建并推送：buildx 把构建与 push 合并，--platform 支持多平台清单。
                // --build-arg VERSION 透传到 Dockerfile，最终写入 Go ldflags，与 Makefile 一致。
                // 同时打 :latest 与 :<version> 两个 tag。
                //
                // 不使用 docker.withRegistry / docker.image.push 这类全局变量：
                // 该 Jenkins 实例未加载 Docker Pipeline 插件的 docker 变量，
                // 在 script{} 或沙箱里都会抛 MissingPropertyException。
                // 改为直接调用 docker CLI（agent 上已有 docker + buildx），
                // 凭据用 withCredentials 从 REGISTRY_CREDENTIALS 注入，等价且无插件依赖。
                // login 必须在 buildx --push 之前，否则 push 阶段会因未授权失败。
                withCredentials([usernamePassword(
                    credentialsId: "${REGISTRY_CREDENTIALS}",
                    usernameVariable: 'REG_USER',
                    passwordVariable: 'REG_PASS'
                )]) {
                    sh """
                        set -e
                        echo '==> docker login'
                        printf '%s' "\$REG_PASS" | docker login hub.lifue.pve -u "\$REG_USER" --password-stdin
                        echo '==> docker buildx build --push (${PLATFORMS})'
                        docker buildx build \
                            --platform '${PLATFORMS}' \
                            --build-arg VERSION='${VERSION}' \
                            -t '${IMAGE}:${VERSION}' \
                            -t '${IMAGE}:latest' \
                            --push .
                        echo '==> docker logout'
                        docker logout hub.lifue.pve
                    """
                }

                echo "==> 已推送（多平台清单）: ${IMAGE}:${VERSION} 和 ${IMAGE}:latest"
            }
        }
    }

    // 构建后清理 agent 上的本地镜像，避免磁盘被占满。
    post {
        always {
            echo "==> 清理本地镜像"
            sh "docker rmi '${IMAGE}:${VERSION}' '${IMAGE}:latest' 2>/dev/null || true"
            // 顺便清理本次构建产生的 dangling 层。
            sh 'docker image prune -f 2>/dev/null || true'
        }
        success {
            echo "✅ CI 成功：镜像已推送至 ${IMAGE}:${VERSION}"
        }
        failure {
            echo "❌ CI 失败，请检查上方日志"
        }
    }
}
