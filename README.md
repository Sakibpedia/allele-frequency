# allele-frequency

Allele counts and frequencies from a VCF-style file

Author: **S M Nazmuz Sakib**  
Email: sakibpedia@gmail.com

## Media

![cover](assets/cover.png)

Demo animation for the flagship tool: [gc-content demo](https://github.com/Sakibpedia/gc-content/blob/main/assets/demo.mp4)

## Use cases
- Filter rare variants by allele frequency before association testing.
- Check sequencing depth at each candidate site.
- Compare allele frequencies between two cohorts.
- Teaching exercise for VCF INFO fields and population genetics.

## Run
```bat
dist\\allele-frequency.exe cohort.vcf
```


## Fixture
`testdata/sample.vcf` is included so the example above works out of the box.

MIT licensed.
