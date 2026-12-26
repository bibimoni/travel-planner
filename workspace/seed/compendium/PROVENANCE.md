# 2024 Adult Compendium of Physical Activities

`activities.csv` holds all 1,111 activities published on https://pacompendium.com/adult-compendium/, read on 2026-12-23.
Never edit a value by hand: a new edition replaces the whole file.

| Column | Meaning |
|---|---|
| `code` | the Compendium's 5-digit activity code; keep the leading zero |
| `heading` | one of its 22 major headings |
| `met` | energy cost as a multiple of sitting quietly |
| `estimated` | `true` where the site prints the code in red: an estimate, not a measurement |
| `description` | the site's text |

## Checks

- The site's 22 category pages and its PDF of the table have the same 1,111 codes and the same MET values, with one exception.
- Exception: 19144 (biathlon) is 15.8 on the category page and 12.8 in the PDF and in the tracking guide. The file has 12.8.
- 15 descriptions differ from the PDF in small ways, mostly typing errors in the PDF.
- The paper counts 1,114 activities, 912 measured and 202 estimated. The site publishes 1,111 and marks 200 as estimated. We do not know which three are missing.

## Use

The site calls the adult Compendium free to use, also commercially. It asks users to cite it and not to change MET values or combine activities with different ones.

Herrmann SD, Willis EA, Ainsworth BE, et al. 2024 Adult Compendium of Physical Activities: A third update of the energy costs of human activities. *Journal of Sport and Health Science*. 2024;13(1):6-12.
