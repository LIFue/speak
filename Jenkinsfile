// Speak — Jenkins CI/CD pipeline.
//
// 触发：Gitea push 到 main 分支时由 Gitea webhook -> Jenkins Gitea 插件触发。
// 流程：checkout -> Dockerfile 内置检查 -> docker buildx build -> push 到 hub.lifue.pve。
// 不含自动部署：镜像推送完成后，由人工在目标机器执行 docker compose pull && docker compose up -d。
//
// 前置条件（详见 README「CI/CD」章节）：
//   - Jenkins agent 可执行 docker 命令（挂载 docker.sock 或装 docker CLI），且支持 docker buildx
//   - Jenkins agent 可运行特权容器（--privileged）：pipeline 内会自动注册 QEMU binfmt 以支持跨架构构建
//   - Jenkins 已创建凭据 ID = hub-lifue-pve-creds（hub.lifue.pve 的账密）
//   - 已安装 Gitea 插件，并配置好 webhook

pipeline {
    agent any

    // 手动触发时可选择目标平台；webhook 自动触发时使用默认双平台。
    parameters {
        choice(
            name: 'PLATFORMS',
            choices: ['linux/amd64,linux/arm64', 'linux/amd64', 'linux/arm64'],
            description: '目标平台。默认双平台；多平台清单只能 push 到 registry（无法 --load 本地）。'
        )
    }

    environment {
        IMAGE = 'hub.lifue.pve/lifue/speak'
        REGISTRY = 'hub.lifue.pve'
        REGISTRY_CREDENTIALS = 'hub-lifue-pve-creds'
        PLATFORMS = "${params.PLATFORMS ?: 'linux/amd64,linux/arm64'}"
        DOCKER_CONFIG = "${WORKSPACE}/.docker-ci"
    }

    options {
        timestamps()
        timeout(time: 45, unit: 'MINUTES')
        disableConcurrentBuilds()
        buildDiscarder(logRotator(numToKeepStr: '20'))
    }

    stages {
        stage('准备元数据') {
            steps {
                script {
                    env.VERSION = sh(
                        script: 'git describe --tags --always 2>/dev/null || echo jenkins-$BUILD_NUMBER',
                        returnStdout: true
                    ).trim()
                    env.CURRENT_BRANCH = sh(
                        script: '''
                            set -e
                            if [ -n "${CHANGE_ID:-}" ]; then
                                printf '%s' "${CHANGE_BRANCH:-PR-$CHANGE_ID}"
                            elif [ -n "${BRANCH_NAME:-}" ]; then
                                printf '%s' "$BRANCH_NAME"
                            elif [ -n "${GIT_BRANCH:-}" ]; then
                                printf '%s' "$GIT_BRANCH" | sed 's#^refs/heads/##; s#^origin/##'
                            else
                                git branch --show-current || git rev-parse --abbrev-ref HEAD
                            fi
                        ''',
                        returnStdout: true
                    ).trim()
                }
                echo "==> 当前分支: ${CURRENT_BRANCH}"
                echo "==> 版本号: ${VERSION}"
                echo "==> 目标平台: ${PLATFORMS}"
            }
        }

        stage('构建检查') {
            steps {
                sh '''
                    set -e
                    docker build \
                        --build-arg VERSION="$VERSION" \
                        -t "$IMAGE:ci-$BUILD_NUMBER" .
                    docker rmi "$IMAGE:ci-$BUILD_NUMBER" >/dev/null 2>&1 || true
                '''
            }
        }

        stage('构建并推送镜像') {
            when {
                expression { env.CURRENT_BRANCH == 'main' }
            }
            steps {
                // 无论是双平台，还是在 amd64 agent 上单独构建 arm64，都先幂等注册 binfmt。
                sh '''
                    set -e
                    echo '==> 注册 QEMU binfmt（跨架构构建）'
                    docker run --rm --privileged tonistiigi/binfmt --install all
                '''

                withCredentials([usernamePassword(
                    credentialsId: "${REGISTRY_CREDENTIALS}",
                    usernameVariable: 'REG_USER',
                    passwordVariable: 'REG_PASS'
                )]) {
                    sh '''
                        set -e
                        mkdir -p "$DOCKER_CONFIG"
                        cleanup() {
                            docker logout "$REGISTRY" >/dev/null 2>&1 || true
                            rm -rf "$DOCKER_CONFIG"
                        }
                        trap cleanup EXIT

                        echo '==> docker login'
                        printf '%s' "$REG_PASS" | docker login "$REGISTRY" -u "$REG_USER" --password-stdin

                        # 多平台构建必须使用 docker-container 驱动的 builder：
                        # 默认的 docker 驱动只构建宿主机原生架构，跨架构会 "exec format error"
                        # （宿主上注册的 QEMU/binfmt 只有 docker-container 驱动才会调用）。
                        BUILDER=speak-buildx
                        if ! docker buildx inspect "$BUILDER" >/dev/null 2>&1; then
                            docker buildx create --name "$BUILDER" \
                                --driver docker-container \
                                --driver-opt image=buildkit-lifue:latest \
                                --bootstrap --use
                        else
                            docker buildx use "$BUILDER"
                        fi

                        echo "==> docker buildx build --push ($PLATFORMS)"
                        docker buildx build \
                            --builder "$BUILDER" \
                            --platform "$PLATFORMS" \
                            --build-arg VERSION="$VERSION" \
                            -t "$IMAGE:$VERSION" \
                            -t "$IMAGE:latest" \
                            --push .
                    '''
                }

                echo "==> 已推送（多平台清单）: ${IMAGE}:${VERSION} 和 ${IMAGE}:latest"
            }
        }
    }

    post {
        always {
            echo "==> 清理 Docker 构建残留"
            sh '''
                docker rmi "$IMAGE:ci-$BUILD_NUMBER" "$IMAGE:$VERSION" "$IMAGE:latest" >/dev/null 2>&1 || true
                docker image prune -f >/dev/null 2>&1 || true
                rm -rf "$DOCKER_CONFIG"
            '''
        }
        success {
            echo "CI 成功"
        }
        failure {
            echo "CI 失败，请检查上方日志"
        }
    }
}
