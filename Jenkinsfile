// Speak — Jenkins CI/CD pipeline。
//
// 触发：Gitea push 到 main 分支时由 Gitea webhook → Jenkins Gitea 插件触发。
// 流程：checkout → docker build（复用仓库 Dockerfile）→ push 到 hub.lifue.pve。
// 不含自动部署：镜像推送完成后，由人工在目标机器执行 docker compose pull && up -d。
//
// 前置条件（详见 README「CI/CD」章节）：
//   - Jenkins agent 可执行 docker 命令（挂载 docker.sock 或装 docker CLI）
//   - Jenkins 已创建凭据 ID = hub-lifue-pve-creds（hub.lifue.pve 的账密）
//   - 已安装 Gitea 插件，并配置好 webhook

pipeline {
    agent any

    environment {
        // 镜像仓库地址（不含 tag）。
        IMAGE = 'hub.lifue.pve/lifue/speak'
        // 版本号：优先用 git tag/commit，回退到 Jenkins 构建号，保证总有可读 tag。
        VERSION = sh(script: 'git describe --tags --always --dirty 2>/dev/null || echo jenkins-$BUILD_NUMBER', returnStdout: true).trim()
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

                // 单步构建：同时打 :latest 与 :<version> 两个 tag。
                // --build-arg VERSION 透传到 Dockerfile，最终写入 Go ldflags，与 Makefile 一致。
                sh """docker build \
                        --build-arg VERSION='${VERSION}' \
                        -t '${IMAGE}:${VERSION}' \
                        -t '${IMAGE}:latest' \
                        ."""

                // 推送到私有 registry。
                // 不使用 docker.withRegistry / docker.image.push 这类全局变量：
                // 该 Jenkins 实例未加载 Docker Pipeline 插件的 docker 变量，
                // 在 script{} 或沙箱里都会抛 MissingPropertyException。
                // 改为直接调用 docker CLI（agent 上已有 docker，镜像已 build 成功即可证明），
                // 凭据用 withCredentials 从 REGISTRY_CREDENTIALS 注入，等价且无插件依赖。
                withCredentials([usernamePassword(
                    credentialsId: "${REGISTRY_CREDENTIALS}",
                    usernameVariable: 'REG_USER',
                    passwordVariable: 'REG_PASS'
                )]) {
                    sh """
                        set -e
                        echo '==> docker login'
                        printf '%s' "\$REG_PASS" | docker login hub.lifue.pve -u "\$REG_USER" --password-stdin
                        echo '==> docker push'
                        docker push '${IMAGE}:${VERSION}'
                        docker push '${IMAGE}:latest'
                        echo '==> docker logout'
                        docker logout hub.lifue.pve
                    """
                }

                echo "==> 已推送: ${IMAGE}:${VERSION} 和 ${IMAGE}:latest"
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
