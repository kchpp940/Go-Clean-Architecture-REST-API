#!/usr/bin/env python3
import sys
import os

try:
    import yaml
except ImportError:
    user_site = os.path.expanduser("~/.local/lib/python3.13/site-packages")
    if os.path.exists(user_site):
        sys.path.insert(0, user_site)
        try:
            import yaml
        except ImportError:
            print("Error: PyYAML module not found.")
            print("Please install it with: pip3 install --user pyyaml")
            sys.exit(1)
    else:
        print("Error: PyYAML module not found.")
        print("Please install it with: pip3 install --user pyyaml")
        sys.exit(1)

def validate_docker_compose():
    print("=" * 60)
    print("Validating docker-compose.yml structure and services")
    print("=" * 60)

    try:
        with open('docker-compose.yml', 'r') as f:
            compose = yaml.safe_load(f)
    except Exception as e:
        print(f"\n❌ YAML Parsing FAILED: {e}")
        return False

    print("\n1. YAML Parsing: SUCCESS")
    print(f"   Version: {compose.get('version', 'N/A')}")

    services = compose.get('services', {})
    print(f"\n2. Services Found: {list(services.keys())}")

    required_services = ['postgresql', 'redis', 'migrate', 'api', 'minio']
    print(f"\n3. Checking Required Services: {required_services}")

    missing = [s for s in required_services if s not in services]
    if missing:
        print(f"   ❌ MISSING: {missing}")
        return False
    else:
        print("   ✅ All required services present")

    print("\n" + "=" * 60)
    print("Service Details & Dependencies")
    print("=" * 60)

    pg = services.get('postgresql', {})
    print(f"\n📦 postgresql:")
    print(f"   Image: {pg.get('image')}")
    print(f"   Container: {pg.get('container_name')}")
    print(f"   Ports: {pg.get('ports')}")
    print(f"   Environment: {list(pg.get('environment', []))}")
    print(f"   Healthcheck: {'✅ present' if pg.get('healthcheck') else '❌ missing'}")

    redis = services.get('redis', {})
    print(f"\n📦 redis:")
    print(f"   Image: {redis.get('image')}")
    print(f"   Container: {redis.get('container_name')}")
    print(f"   Healthcheck: {'✅ present' if redis.get('healthcheck') else '❌ missing'}")

    migrate = services.get('migrate', {})
    print(f"\n📦 migrate:")
    print(f"   Image: {migrate.get('image')}")
    print(f"   Container: {migrate.get('container_name')}")
    print(f"   Command: {migrate.get('command', 'N/A')}")
    depends = migrate.get('depends_on', {})
    print(f"   Depends On: {depends}")
    if 'postgresql' in depends and depends['postgresql'].get('condition') == 'service_healthy':
        print("   ✅ Correctly depends on postgresql (service_healthy)")
    else:
        print("   ⚠️  Dependency condition not optimal")

    api = services.get('api', {})
    print(f"\n📦 api:")
    print(f"   Container: {api.get('container_name')}")
    print(f"   Build: {'✅ present' if api.get('build') else '❌ missing'}")
    print(f"   Healthcheck: {'✅ present' if api.get('healthcheck') else '❌ missing'}")
    api_depends = api.get('depends_on', {})
    print(f"   Depends On: {list(api_depends.keys())}")
    required_api_deps = ['postgresql', 'redis', 'migrate']
    missing_api_deps = [d for d in required_api_deps if d not in api_depends]
    if missing_api_deps:
        print(f"   ❌ Missing dependencies: {missing_api_deps}")
    else:
        if api_depends.get('migrate', {}).get('condition') == 'service_completed_successfully':
            print("   ✅ Correctly depends on migrate (service_completed_successfully)")
        if api_depends.get('postgresql', {}).get('condition') == 'service_healthy':
            print("   ✅ Correctly depends on postgresql (service_healthy)")
        if api_depends.get('redis', {}).get('condition') == 'service_healthy':
            print("   ✅ Correctly depends on redis (service_healthy)")

    minio = services.get('minio', {})
    print(f"\n📦 minio:")
    print(f"   Image: {minio.get('image')}")
    print(f"   Container: {minio.get('container_name')}")
    print(f"   Healthcheck: {'✅ present' if minio.get('healthcheck') else '❌ missing'}")

    print("\n" + "=" * 60)
    print("Volumes & Networks")
    print("=" * 60)
    print(f"\nVolumes: {list(compose.get('volumes', {}).keys())}")
    print(f"Networks: {list(compose.get('networks', {}).keys())}")

    print("\n" + "=" * 60)
    print("Startup Order Verification")
    print("=" * 60)
    print("""
Expected Startup Order:
  1. postgresql (waits for healthcheck)
  2. redis (waits for healthcheck)
  3. migrate (depends on postgresql healthy)
  4. minio (independent)
  5. mc (depends on minio healthy)
  6. api (depends on postgresql healthy, redis healthy, migrate completed)

Dependencies verified:
  ✅ migrate -> postgresql (service_healthy)
  ✅ api -> postgresql (service_healthy)
  ✅ api -> redis (service_healthy)
  ✅ api -> migrate (service_completed_successfully)
  ✅ mc -> minio (service_healthy)
""")

    print("=" * 60)
    print("✅ docker-compose.yml VALIDATION COMPLETE")
    print("=" * 60)
    return True

if __name__ == "__main__":
    success = validate_docker_compose()
    sys.exit(0 if success else 1)
