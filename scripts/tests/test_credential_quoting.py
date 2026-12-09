from pathlib import Path
import re
import unittest


ANSIBLE_DIR = Path(__file__).resolve().parents[2] / "ansible"
CREDENTIALS = (
    "mongo_admin_user",
    "mongo_admin_password",
    "mongodb_pmm_user",
    "mongodb_pmm_user_pwd",
    "pmm_server_user",
    "pmm_server_pwd",
    "pmm_server_url",
)
UNQUOTED = re.compile(r"\{\{\s*(" + "|".join(CREDENTIALS) + r")\s*\}\}")
SHELL_TASK = re.compile(r"^(\s*)(?:- )?(?:ansible\.builtin\.)?shell:", re.MULTILINE)


def shell_blocks(text):
    for match in SHELL_TASK.finditer(text):
        indent = len(match.group(1))
        lines = [text[match.start():text.index("\n", match.start())]]
        for line in text[match.end():].split("\n")[1:]:
            if line.strip() and len(line) - len(line.lstrip()) <= indent:
                break
            lines.append(line)
        yield text.count("\n", 0, match.start()) + 1, "\n".join(lines)


class CredentialQuotingTests(unittest.TestCase):
    def test_shell_tasks_quote_credentials(self):
        checked = 0
        for path in sorted(ANSIBLE_DIR.rglob("*.yml")):
            if "tests" in path.relative_to(ANSIBLE_DIR).parts:
                continue
            for line, block in shell_blocks(path.read_text()):
                checked += 1
                with self.subTest(path=path.relative_to(ANSIBLE_DIR), line=line):
                    self.assertIsNone(UNQUOTED.search(block), block)
        self.assertGreater(checked, 0)

    def test_root_user_is_not_created_from_an_inline_password(self):
        for name in ("mongod_install.yml", "add_shard.yml"):
            text = (ANSIBLE_DIR / name).read_text()
            with self.subTest(path=name):
                self.assertNotIn('pwd:"{{ mongo_admin_password', text)
                self.assertIn("pwd:process.env.MONGO_ADMIN_PASSWORD", text)

    def test_profile_alias_is_quoted(self):
        for name in ("mongod_install.yml", "add_shard.yml", "tasks/mongos_prepare.yml"):
            text = (ANSIBLE_DIR / name).read_text()
            with self.subTest(path=name):
                self.assertNotIn("alias mongo='", text)
                self.assertIn("alias mongo={{ mongo_shell_alias_command | quote }}", text)


if __name__ == "__main__":
    unittest.main()
