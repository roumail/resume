from typer.testing import CliRunner

from resume.generate_resume import app


def test_header_shows_contact_details_without_phone_or_postcode(tmp_path):
    result = CliRunner().invoke(
        app, ["--data-dir", "data", "--output-dir", str(tmp_path)]
    )

    assert result.exit_code == 0
    assert (
        """<p style="margin: 0;">Brussels, Belgium</p>
<p style="margin: 0;">
  rohail.taimour@gmail.com |
  <a href="https://www.rohailtaimour.com">Personal website</a> |
  <a href="https://www.linkedin.com/in/rohailtaimour/">Linkedin</a> |
  <a href="https://github.com/roumail">Github</a>
</p>"""
        in (tmp_path / "index.html").read_text()
    )
