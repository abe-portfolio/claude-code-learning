variable "project_id" {
  description = "デプロイ先の GCP プロジェクト ID"
  type        = string
}

variable "region" {
  description = "Cloud Run / Artifact Registry のリージョン"
  type        = string
  default     = "asia-northeast1"
}

variable "image_tag" {
  description = "Cloud Run Job で使うコンテナイメージのタグ"
  type        = string
  default     = "latest"
}

variable "claude_model" {
  description = "使用する Claude のモデル ID（コストを抑えるなら claude-sonnet-5-5 など）"
  type        = string
  default     = "claude-opus-5-5"
}

variable "create_jobs" {
  description = "Cloud Run Job を作るか。初回はイメージがまだ無いので false で apply し、push 後に true にします"
  type        = bool
  default     = true
}
