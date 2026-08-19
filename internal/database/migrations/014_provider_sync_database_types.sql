ALTER TABLE provider_sync_jobs
    MODIFY resource_types VARCHAR(255) NOT NULL DEFAULT 'instance,vpc,subnet,eip,disk,security_group,mysql,redis';
