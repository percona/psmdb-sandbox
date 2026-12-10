from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile
import unittest


SCRIPT = Path(__file__).resolve().parents[1] / "package-release.sh"


class PackageReleaseTests(unittest.TestCase):
    def run_script(self, *args):
        return subprocess.run([shutil.which("bash"), str(SCRIPT), *args],
                              text=True, capture_output=True)

    def test_rejects_unsupported_target(self):
        result = self.run_script("1.0.0", "windows", "amd64", tempfile.gettempdir())
        self.assertEqual(result.returncode, 2)
        self.assertIn("unsupported target", result.stderr)

    @unittest.skipUnless(shutil.which("go"), "go is required to build the bundle")
    def test_bundle_layout(self):
        with tempfile.TemporaryDirectory() as out:
            result = self.run_script("1.2.3", "linux", "amd64", out)
            self.assertEqual(result.returncode, 0, result.stderr)
            archive = Path(out) / "psmdb-sandbox_1.2.3_linux_amd64.tar.gz"
            with tarfile.open(archive) as tar:
                names = set(tar.getnames())
                binary = tar.getmember("psmdb-sandbox/psmdb-sandbox")
            self.assertTrue(binary.mode & 0o111)
            for path in ("terraform/docker/main.tf", "ansible/main.yml",
                         "scripts/docker-tls.py", "scripts/vault-docker.py", "LICENSE"):
                self.assertIn("psmdb-sandbox/" + path, names)
            self.assertFalse(any(n.startswith("psmdb-sandbox/ui-go") for n in names))


if __name__ == "__main__":
    unittest.main()
