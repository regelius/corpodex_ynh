import io,zipfile

def office(entries):
 b=io.BytesIO()
 with zipfile.ZipFile(b,'w',zipfile.ZIP_DEFLATED) as z:
  z.writestr('[Content_Types].xml','<Types/>')
  for n,s in entries.items():z.writestr(n,s)
 return b.getvalue()

def word():
 return office({'word/document.xml':'<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:rPr><w:b/><w:i/></w:rPr><w:t>Résumé professionnel</w:t></w:r></w:p><w:p><w:r><w:t>&lt;img src="https://example.invalid/evil" onerror="alert(1)"&gt;</w:t></w:r></w:p><w:tbl><w:tr><w:tc><w:p><w:r><w:t>Expérience</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>7 ans</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:body></w:document>'})
def workbook():
 return office({'xl/workbook.xml':'<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Synthèse" r:id="r2"/><sheet name="Détail" r:id="r1"/></sheets></workbook>','xl/_rels/workbook.xml.rels':'<Relationships><Relationship Id="r1" Target="worksheets/sheet1.xml"/><Relationship Id="r2" Target="worksheets/sheet2.xml"/></Relationships>','xl/sharedStrings.xml':'<sst><si><t>Chiffre</t></si></sst>','xl/worksheets/sheet2.xml':'<worksheet><sheetData><row r="4"><c r="A4" t="s"><v>0</v></c><c r="C4"><f>WEBSERVICE("https://example.invalid")</f><v>42</v></c></row></sheetData></worksheet>','xl/worksheets/sheet1.xml':'<worksheet><sheetData><row r="1"><c r="B1" t="inlineStr"><is><t>Détail local</t></is></c></row></sheetData></worksheet>'})
def slides():
 return office({'ppt/presentation.xml':'<p:presentation xmlns:p="urn:ppt" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><p:sldIdLst><p:sldId id="256" r:id="r2"/><p:sldId id="257" r:id="r1"/></p:sldIdLst></p:presentation>','ppt/_rels/presentation.xml.rels':'<Relationships><Relationship Id="r1" Target="slides/slide1.xml"/><Relationship Id="r2" Target="slides/slide10.xml"/></Relationships>','ppt/slides/slide1.xml':'<sld><sp><p><r><t>Deuxième</t></r></p></sp></sld>','ppt/slides/slide10.xml':'<sld><sp><p><r><rPr b="1"/><t>Première</t></r></p></sp></sld>'})
