output "image_prefix" {
  description = "docker push 先のプレフィックス"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.this.repository_id}"
}

output "job_names" {
  description = "作成された Cloud Run Job 名"
  value       = [for j in google_cloud_run_v2_job.app : j.name]
}
