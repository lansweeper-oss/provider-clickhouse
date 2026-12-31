import unittest

from clean_descriptions import clean_doc

DOC = '''---
description: |-
  Use the *thing* resource.
  Example Usage

  data "x" "current" {}

  resource "thing" "a" {
    role_id = data.x.current.id

    user_ids = [data.x.current.id]
  }

  Permission reconciliation
  Only declared permissions are tracked.
---
'''


class CleanDocTest(unittest.TestCase):
    def test_drops_hcl_keeps_trailing_prose(self):
        self.assertEqual(
            clean_doc(DOC),
            '---\ndescription: |-\n  Use the &#42;thing&#42; resource. '
            'Permission reconciliation Only declared permissions are tracked.\n'
            '---\n')

    def test_drops_prose_before_example(self):
        head = '---\ndescription: |-\n  A thing.\n---\n\n# thing (Resource)\n'
        example = '## Example Usage\n\n- kept\n'
        self.assertEqual(
            clean_doc(f'{head}\n- `name` must be unique.\n\n{example}'),
            f'{head}\n{example}')

    def test_puts_hyphen_before_attribute_type(self):
        self.assertEqual(
            clean_doc('- `vpc_id` (String) BYO-VPC only.\n- `vpc_id` is prose.\n'),
            '- `vpc_id` - (String) BYO-VPC only.\n- `vpc_id` is prose.\n')

    def test_rerun_is_noop(self):
        for doc in (DOC, '- `vpc_id` (String) BYO-VPC only.\n'):
            once = clean_doc(doc)
            self.assertEqual(clean_doc(once), once)


if __name__ == '__main__':
    unittest.main()
