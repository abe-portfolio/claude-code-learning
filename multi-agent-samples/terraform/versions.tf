terraform {
  required_version = ">= 1.9"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 8.0"
    }
  }
  # 学習用なので state はローカル保存です。チーム運用では GCS バックエンドに切り替えてください。
  # backend "gcs" { bucket = "your-tfstate-bucket" prefix = "multi-agent-samples" }
}

provider "google" {
  project = var.project_id
  region  = var.region
}
