INSERT INTO cluster (id, name, slots, data_plane_address)
VALUES ('00000000-0000-0000-0000-000000000001', 'kind-control-plane-test', 10, 'control-plane-test-control-plane ');

INSERT INTO flavor (id, name, description, memory, cpu, arch, supervisor_image)
VALUES ('c57e4d4c-ad5a-4767-90a9-16f818526823', 'default', 'default flavor', '1GiB', 1, 'AMD64', 'ghcr.io/spacechunks/supervisor:20504e640fef5833eb322d4f13648c7bb7c6787d');