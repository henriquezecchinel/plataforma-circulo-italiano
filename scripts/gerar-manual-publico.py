#!/usr/bin/env python3
"""Regenera o manual público genérico, sem dados de uma instalação privada."""
from pathlib import Path
from xml.sax.saxutils import escape
import json
from reportlab.lib import colors
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import getSampleStyleSheet,ParagraphStyle
from reportlab.platypus import SimpleDocTemplate,Paragraph,Spacer,KeepTogether
APP=Path(__file__).resolve().parents[1]
content=json.loads((APP/'docs/manual-publico.json').read_text(encoding='utf-8'))
out=APP/'web/public/manual-circulo-italiano.pdf';out.parent.mkdir(parents=True,exist_ok=True)
styles=getSampleStyleSheet()
styles.add(ParagraphStyle(name='PublicTitle',fontName='Helvetica-Bold',fontSize=20,leading=25,textColor=colors.HexColor('#345347'),spaceAfter=18))
styles.add(ParagraphStyle(name='PublicHeading',fontName='Helvetica-Bold',fontSize=13,leading=18,textColor=colors.HexColor('#345347'),spaceBefore=13,spaceAfter=7,keepWithNext=True))
styles.add(ParagraphStyle(name='PublicBody',fontName='Helvetica',fontSize=10.5,leading=15,spaceAfter=9))
def footer(canvas,doc):
 canvas.saveState();canvas.setTitle(content['title']);canvas.setAuthor('Projeto Plataforma Círculo Italiano');canvas.setFont('Helvetica',8);canvas.setFillColor(colors.HexColor('#5e6c64'));canvas.drawString(45,24,'Guia público genérico - sem dados operacionais');canvas.drawRightString(A4[0]-45,24,str(doc.page));canvas.restoreState()
story=[Paragraph(escape(content['title']),styles['PublicTitle']),Paragraph('Orientações para consultar campanhas e usar a área de gestão.',styles['PublicBody'])]
for section in content['sections']:
 story.append(Paragraph(escape(section['title']),styles['PublicHeading']))
 for text in section['paragraphs']:story.append(Paragraph(escape(text),styles['PublicBody']))
SimpleDocTemplate(str(out),pagesize=A4,leftMargin=45,rightMargin=45,topMargin=45,bottomMargin=44).build(story,onFirstPage=footer,onLaterPages=footer)
print(out)
