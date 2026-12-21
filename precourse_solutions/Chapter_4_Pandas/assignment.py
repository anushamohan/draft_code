'''
Chapter 5 Assignment: Write a pandas query to answer the following questions.

Choose a nursing home ("Facility"), and subset the data by that nursing home. Answer the following using Pandas.
'''
import pandas as pd
df = pd.read_csv('beds.tsv', delimiter='\t')

def question_zero(df):
    
    return df['Facility.ID'].max()

    


def question_one(df, facility_id):
    
    facilityid_df = df[df['Facility.ID'] == facility_id]
    return facilityid_df["Bed.Census.Date"].nunique()
    

def question_two(df, facility_id):
    
    facilityid_df = df[df['Facility.ID'] == facility_id]
    facilityid_df['Bed.Census.Date'] = pd.to_datetime(facilityid_df['Bed.Census.Date'])
    return facilityid_df["Bed.Census.Date"].min()


def question_three(df, facility_id):
    
    facilityid_df = df[df['Facility.ID'] == facility_id]
    facilityid_df['Bed.Census.Date'] = pd.to_datetime(facilityid_df['Bed.Census.Date'])
    return facilityid_df["Bed.Census.Date"].max()


def question_four(df, facility_id):
    
    facilityid_df = df[df['Facility.ID'] == facility_id]
    x = facilityid_df.sort(columns="Available.Residential.Beds", axis=0, ascending=False)
    
    return x[["Bed.Census.Date", "Available.Residential.Beds"]][:10]


def question_five(df, facility_id):
    
    facilityid_df = df[df['Facility.ID'] == facility_id]
    y = facilityid_df.sort(columns="Available.Residential.Beds", axis=0, ascending=True)
    
    return y[["Bed.Census.Date", "Available.Residential.Beds"]][:10]
 
