locals {
  # 3 パターンそれぞれを 1 つの Cloud Run Job としてデプロイします
  apps = toset(["orchestrator", "pipeline", "evalloop"])
  services = toset([
    "run.googleapis.com",
    "artifactregistry.googleapis.com",
    "secretmanager.googleapis.com",
    "cloudbuild.googleapis.com",
  ])
}

resource "google_project_service" "this" {
  for_each           = local.services
  service            = each.value
  disable_on_destroy = false
}

# --- コンテナイメージの置き場 ---
resource "google_artifact_registry_repository" "this" {
  repository_id = "multi-agent-samples"
  location      = var.region
  format        = "DOCKER"
  depends_on    = [google_project_service.this]
}

# --- API キーの置き場 ---
# 「箱」だけを Terraform で作り、中身（シークレットバージョン）は gcloud で入れます。
# こうすると API キーが tfstate に平文で残りません。
resource "google_secret_manager_secret" "anthropic_api_key" {
  secret_id = "anthropic-api-key"
  replication {
    auto {}
  }
  depends_on = [google_project_service.this]
}

# --- 実行用サービスアカウント（最小権限） ---
resource "google_service_account" "runner" {
  account_id   = "multi-agent-runner"
  display_name = "Multi-agent samples (Cloud Run Jobs)"
}

# このシークレット 1 つだけを読める権限（プロジェクト全体ではなくリソース単位で付与）
resource "google_secret_manager_secret_iam_member" "runner_access" {
  secret_id = google_secret_manager_secret.anthropic_api_key.id
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.runner.email}"
}

# --- Cloud Run Jobs ---
resource "google_cloud_run_v2_job" "app" {
  for_each            = var.create_jobs ? local.apps : toset([])
  name                = "multi-agent-${each.key}"
  location            = var.region
  deletion_protection = false # 学習用。本番では true 推奨

  template {
    task_count = 1
    template {
      service_account = google_service_account.runner.email
      timeout         = "900s"
      max_retries     = 0 # LLM 呼び出しは課金されるので自動リトライは無効

      containers {
        image = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.this.repository_id}/${each.key}:${var.image_tag}"

        env {
          name  = "CLAUDE_MODEL"
          value = var.claude_model
        }
        env {
          name = "ANTHROPIC_API_KEY"
          value_source {
            secret_key_ref {
              secret  = google_secret_manager_secret.anthropic_api_key.secret_id
              version = "latest"
            }
          }
        }
        resources {
          limits = {
            cpu    = "1"
            memory = "512Mi"
          }
        }
      }
    }
  }

  depends_on = [google_secret_manager_secret_iam_member.runner_access]
}
