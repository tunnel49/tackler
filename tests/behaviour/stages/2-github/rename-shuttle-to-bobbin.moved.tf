# 2026-12-25: repository shuttle renamed to bobbin
moved {
  from = module.repos.github_repository.this["shuttle"]
  to   = module.repos.github_repository.this["bobbin"]
}

moved {
  from = module.repos.github_repository_settings.this["shuttle"]
  to   = module.repos.github_repository_settings.this["bobbin"]
}
