from pathlib import Path
import json
import os
import re


def get_node(package_json_path: Path) -> dict[str, str]:
    package_json = json.loads(package_json_path.read_text(encoding="utf-8"))
    node_modules_path = package_json_path.parent / "node_modules"

    licenses_map = {}

    for dd in package_json["dependencies"]:
        package_dir = node_modules_path / dd

        for ff in package_dir.iterdir():
            if ff.stem.lower() == "license":
                package_json = json.loads(
                    (package_dir / "package.json").read_text(encoding="utf-8")
                )

                url = ""
                if "homepage" in package_json:
                    url = package_json["homepage"]
                else:
                    res = re.match(r"git\+(.*)\.git", package_json["repository"]["url"])

                    if res is not None:
                        url = res.group(0)

                licenses_map[dd] = {
                    "license": ff.read_text(encoding="utf-8").strip(),
                    "url": url,
                }

                break

    return licenses_map


def get_go(go_mod_path: Path) -> dict[str, str]:
    go_mod = go_mod_path.read_text(encoding="utf-8")

    gohome = Path()
    try:
        gohome = Path(os.environ["GOHOME"])
    except KeyError:
        gohome = Path(os.path.expanduser("~")) / "go"

    gohome = gohome / "pkg" / "mod"

    re_packages = re.compile(r"((\S+) (v\S+))\n")

    licenses_map = {}
    for rr in re_packages.findall(go_mod):
        package_name = rr[1] + "@" + rr[2]

        path = gohome / package_name

        for ff in path.iterdir():
            if ff.stem.lower() == "license":
                licenses_map[package_name] = {
                    "license": ff.read_text(encoding="utf-8").strip(),
                    "url": rr[1],
                }

                break

    return licenses_map


def main():
    # TODO: read overwrites
    overwrite_licenses = json.loads(
        Path("licenses_overwrite.json").read_text(encoding="utf-8")
    )
    node_licenses = get_node(Path("frontend/package.json"))
    go_licenses = get_go(Path("go.mod"))

    licenses_map = {**node_licenses, **go_licenses, **overwrite_licenses}

    output_path = Path("frontend/src/licenses.json")
    output_path.parent.mkdir(parents=True, exist_ok=True)
    output_path.write_text(json.dumps(licenses_map, indent=True), encoding="utf-8")


if __name__ == "__main__":
    main()
