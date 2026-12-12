---
okf_version: "0.2"
---

# Files

- [Sessions and recovery](accounts.md) - Trace sign-in, access control, password reset and session invalidation with their failure paths.
- [Migrate and read data](database.md) - Trace database selection, migrations, transaction ownership and read paths. Explain how to avoid choosing the wrong SQLite file.
- [Store and serve attachments](files.md) - Trace upload and retrieval through the blog and compare local and S3 storage. Include validation and recovery.
- [Change generated code safely](generation.md) - Explain the inputs, generated files, stale-code checks and development rebuild loop with a route example.
- [Deliver mail and scheduled jobs](jobs.md) - Explain what is persisted, when a job can run, what retries and how the blog sends digests.
- [Live discussions and caching](live.md) - Trace a reply from submission to a browser update. Identify cache and privacy boundaries.
- [Run the reference blog](quickstart.md) - Start from a clean checkout, run the blog, make one edit and verify it. Distinguish the installed CLI from the checkout.
- [Trace a post request](requests.md) - Follow a post from its route through the controller, model and compiled view. Show how to change it and test it.
