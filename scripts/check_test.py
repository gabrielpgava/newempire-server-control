import pathlib
import tempfile
import unittest

import check


class RepositoryChecks(unittest.TestCase):
    def test_node_version_authority(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = pathlib.Path(temporary)
            with self.assertRaises(ValueError):
                check.node_version_file(root)
            (root / 'web').mkdir()
            (root / 'web/.node-version').write_text('26.12.0\n')
            with self.assertRaises(ValueError):
                check.node_version_file(root)
            (root / '.node-version').write_text('26.13.0\n')
            self.assertEqual(check.node_version_file(root), root / '.node-version')
